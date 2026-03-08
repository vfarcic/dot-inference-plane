package k8s

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vfarcic/dot-inference-plane/api/internal/types"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apiextensionsclient "k8s.io/apiextensions-apiserver/pkg/client/clientset/clientset"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"gopkg.in/yaml.v3"
)

// crossplaneInternalFields are Crossplane-injected fields to filter from CRD schemas.
var crossplaneInternalFields = map[string]bool{
	"compositionRef":                true,
	"resourceRefs":                  true,
	"compositionUpdatePolicy":       true,
	"compositeDeletePolicy":         true,
	"writeConnectionSecretToRef":    true,
	"publishConnectionDetailsTo":    true,
	"claimRef":                      true,
	"compositionRevisionRef":        true,
	"environmentConfigRefs":         true,
	"compositionRevisionSelector":   true,
	"compositionSelector":           true,
	"crossplane":                    true,
}

// ListCompositions returns the names of Crossplane Compositions that target
// the given apiVersion and kind.
func (c *Client) ListCompositions(ctx context.Context, apiVersion, kind string) ([]string, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{
		Group:    "apiextensions.crossplane.io",
		Version:  "v1",
		Resource: "compositions",
	}
	list, err := c.dynClient.Resource(gvr).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing compositions: %w", err)
	}
	var names []string
	for _, item := range list.Items {
		spec, ok := item.Object["spec"].(map[string]any)
		if !ok {
			continue
		}
		ref, ok := spec["compositeTypeRef"].(map[string]any)
		if !ok {
			continue
		}
		refAPI, _ := ref["apiVersion"].(string)
		refKind, _ := ref["kind"].(string)
		if refAPI == apiVersion && refKind == kind {
			names = append(names, item.GetName())
		}
	}
	return names, nil
}

// schemaExcludes maps "resource.group" -> set of dot-notation field paths to hide.
var schemaExcludes map[string]map[string]bool

func init() {
	schemaExcludes = loadSchemaExcludes()
}

func loadSchemaExcludes() map[string]map[string]bool {
	paths := []string{
		"/etc/dot-ip/schema-excludes.yaml",
		"config/schema-excludes.yaml",
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var raw map[string][]string
		if err := yaml.Unmarshal(data, &raw); err != nil {
			slog.Warn("failed to parse schema-excludes.yaml", "error", err)
			return nil
		}
		result := make(map[string]map[string]bool, len(raw))
		for key, paths := range raw {
			set := make(map[string]bool, len(paths))
			for _, p := range paths {
				set[p] = true
			}
			result[key] = set
		}
		slog.Info("loaded schema excludes", "path", p, "resources", len(result))
		return result
	}
	slog.Info("no schema-excludes.yaml found, all fields will be shown")
	return nil
}

type schemaCacheEntry struct {
	fields    []types.FieldDescriptor
	fetchedAt time.Time
}

// Client wraps a Kubernetes clientset and provides helper methods
// for the dot-inference-plane API server.
type Client struct {
	clientset  kubernetes.Interface
	dynClient  dynamic.Interface
	apiextClient apiextensionsclient.Interface
	restConfig *rest.Config
	connected  bool

	schemaMu    sync.RWMutex
	schemaCache map[string]schemaCacheEntry
}

const schemaCacheTTL = 5 * time.Minute

// NewClient creates a Kubernetes client. It first tries in-cluster config
// (for running inside a pod) and falls back to the default kubeconfig
// (for local development). If no K8s configuration is available, it returns
// a disconnected client so the server can still start (health endpoints
// will report not-ready).
func NewClient() (*Client, error) {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		slog.Info("in-cluster config not available, falling back to kubeconfig", "reason", err.Error())
		cfg, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			clientcmd.NewDefaultClientConfigLoadingRules(),
			&clientcmd.ConfigOverrides{},
		).ClientConfig()
		if err != nil {
			slog.Warn("no kubernetes configuration found, running in disconnected mode", "error", err)
			return &Client{connected: false, schemaCache: make(map[string]schemaCacheEntry)}, nil
		}
	}

	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create kubernetes client: %w", err)
	}

	dynClient, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create dynamic client: %w", err)
	}

	apiextClient, err := apiextensionsclient.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create apiextensions client: %w", err)
	}

	return &Client{
		clientset:   cs,
		dynClient:   dynClient,
		apiextClient: apiextClient,
		restConfig:  cfg,
		connected:   true,
		schemaCache: make(map[string]schemaCacheEntry),
	}, nil
}

// Healthy performs a lightweight API call to check cluster connectivity.
func (c *Client) Healthy(ctx context.Context) error {
	if c.clientset == nil {
		return fmt.Errorf("kubernetes client not connected")
	}
	_, err := c.clientset.Discovery().ServerVersion()
	return err
}

// ReadSecret reads a key from a namespaced Secret and returns its value.
func (c *Client) ReadSecret(ctx context.Context, namespace, name, key string) (string, error) {
	if c.clientset == nil {
		return "", fmt.Errorf("kubernetes client not connected")
	}
	secret, err := c.clientset.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("reading secret %s/%s: %w", namespace, name, err)
	}
	val, ok := secret.Data[key]
	if !ok {
		return "", fmt.Errorf("key %q not found in secret %s/%s", key, namespace, name)
	}
	return string(val), nil
}

// GetCRDKind reads a CRD and returns spec.names.kind.
// This is more reliable than naively converting the resource plural name.
func (c *Client) GetCRDKind(ctx context.Context, group, version, resource string) (string, error) {
	if c.apiextClient == nil {
		return "", fmt.Errorf("kubernetes client not connected")
	}
	crdName := resource + "." + group

	// Check if we already have it in the schema cache (CRD was already fetched)
	// We need to fetch the CRD directly to get the kind
	crd, err := c.apiextClient.ApiextensionsV1().CustomResourceDefinitions().Get(ctx, crdName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("getting CRD %s: %w", crdName, err)
	}
	return crd.Spec.Names.Kind, nil
}

// GetCRDSchema reads a CRD and normalizes the .spec OpenAPI schema into FieldDescriptors.
func (c *Client) GetCRDSchema(ctx context.Context, group, version, resource string) ([]types.FieldDescriptor, error) {
	if c.apiextClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}

	cacheKey := group + "/" + version + "/" + resource
	c.schemaMu.RLock()
	if entry, ok := c.schemaCache[cacheKey]; ok && time.Since(entry.fetchedAt) < schemaCacheTTL {
		c.schemaMu.RUnlock()
		return entry.fields, nil
	}
	c.schemaMu.RUnlock()

	// CRD name is resource.group
	crdName := resource + "." + group
	crd, err := c.apiextClient.ApiextensionsV1().CustomResourceDefinitions().Get(ctx, crdName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("getting CRD %s: %w", crdName, err)
	}

	// Find the version schema
	var specProps map[string]apiextensionsv1.JSONSchemaProps
	var requiredFields []string
	for _, v := range crd.Spec.Versions {
		if v.Name == version {
			if v.Schema != nil && v.Schema.OpenAPIV3Schema != nil {
				if specProp, ok := v.Schema.OpenAPIV3Schema.Properties["spec"]; ok {
					specProps = specProp.Properties
					requiredFields = specProp.Required
				}
			}
			break
		}
	}

	if specProps == nil {
		return nil, fmt.Errorf("no spec schema found for %s/%s/%s", group, version, resource)
	}

	// Look up excludes for this resource
	excludeKey := resource + "." + group
	excludes := schemaExcludes[excludeKey]

	fields := normalizeSchema(specProps, requiredFields, excludes, "")

	c.schemaMu.Lock()
	c.schemaCache[cacheKey] = schemaCacheEntry{fields: fields, fetchedAt: time.Now()}
	c.schemaMu.Unlock()

	return fields, nil
}

func normalizeSchema(props map[string]apiextensionsv1.JSONSchemaProps, required []string, excludes map[string]bool, prefix string) []types.FieldDescriptor {
	var fields []types.FieldDescriptor
	for name, prop := range props {
		if crossplaneInternalFields[name] {
			continue
		}
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if excludes[path] {
			continue
		}
		fd := types.FieldDescriptor{
			Name:        name,
			Type:        prop.Type,
			Description: prop.Description,
			Required:    slices.Contains(required, name),
		}
		if len(prop.Enum) > 0 {
			for _, e := range prop.Enum {
				fd.Enum = append(fd.Enum, strings.Trim(string(e.Raw), `"`))
			}
		}
		if prop.Default != nil {
			fd.Default = string(prop.Default.Raw)
		}
		if prop.Type == "object" && len(prop.Properties) > 0 {
			fd.Properties = normalizeSchema(prop.Properties, prop.Required, excludes, path)
		}
		if prop.Type == "array" && prop.Items != nil && prop.Items.Schema != nil {
			itemSchema := prop.Items.Schema
			item := &types.FieldDescriptor{
				Type: itemSchema.Type,
			}
			if itemSchema.Type == "object" && len(itemSchema.Properties) > 0 {
				item.Properties = normalizeSchema(itemSchema.Properties, itemSchema.Required, excludes, path)
			}
			fd.Items = item
		}
		fields = append(fields, fd)
	}
	return fields
}

// ListNamespaces returns the names of all namespaces in the cluster.
func (c *Client) ListNamespaces(ctx context.Context) ([]string, error) {
	if c.clientset == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	nsList, err := c.clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing namespaces: %w", err)
	}
	names := make([]string, 0, len(nsList.Items))
	for _, ns := range nsList.Items {
		names = append(names, ns.Name)
	}
	return names, nil
}

// ListCR lists custom resources across all namespaces via the dynamic client.
func (c *Client) ListCR(ctx context.Context, group, version, resource string) ([]unstructured.Unstructured, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	list, err := c.dynClient.Resource(gvr).Namespace("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", resource, err)
	}
	return list.Items, nil
}

// GetCR gets a single custom resource by name in a namespace.
func (c *Client) GetCR(ctx context.Context, group, version, resource, namespace, name string) (*unstructured.Unstructured, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	obj, err := c.dynClient.Resource(gvr).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("getting %s/%s: %w", resource, name, err)
	}
	return obj, nil
}

// CreateCR creates a custom resource in a namespace.
// Kind is auto-discovered from the CRD to avoid incorrect name conversions.
func (c *Client) CreateCR(ctx context.Context, group, version, resource, namespace, name string, spec map[string]any) (*unstructured.Unstructured, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}

	kind, err := c.GetCRDKind(ctx, group, version, resource)
	if err != nil {
		return nil, fmt.Errorf("discovering kind for %s: %w", resource, err)
	}

	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	obj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": group + "/" + version,
			"kind":       kind,
			"metadata": map[string]any{
				"name":      name,
				"namespace": namespace,
			},
			"spec": spec,
		},
	}
	created, err := c.dynClient.Resource(gvr).Namespace(namespace).Create(ctx, obj, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("creating %s/%s: %w", resource, name, err)
	}
	return created, nil
}

// DeleteCR deletes a custom resource by name in a namespace.
func (c *Client) DeleteCR(ctx context.Context, group, version, resource, namespace, name string) error {
	if c.dynClient == nil {
		return fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	err := c.dynClient.Resource(gvr).Namespace(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting %s/%s: %w", resource, name, err)
	}
	return nil
}

// CreateSecret creates an opaque Secret in the given namespace.
func (c *Client) CreateSecret(ctx context.Context, namespace, name string, data map[string][]byte) error {
	if c.clientset == nil {
		return fmt.Errorf("kubernetes client not connected")
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Type: corev1.SecretTypeOpaque,
		Data: data,
	}
	_, err := c.clientset.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("creating secret %s/%s: %w", namespace, name, err)
	}
	return nil
}

// DeleteSecret deletes a Secret by namespace and name.
func (c *Client) DeleteSecret(ctx context.Context, namespace, name string) error {
	if c.clientset == nil {
		return fmt.Errorf("kubernetes client not connected")
	}
	err := c.clientset.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting secret %s/%s: %w", namespace, name, err)
	}
	return nil
}

// CreateClusterCR creates a cluster-scoped custom resource.
func (c *Client) CreateClusterCR(ctx context.Context, group, version, resource, kind, name string, spec map[string]any, labels map[string]string) (*unstructured.Unstructured, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	metadata := map[string]any{
		"name": name,
	}
	if len(labels) > 0 {
		lbls := make(map[string]any, len(labels))
		for k, v := range labels {
			lbls[k] = v
		}
		metadata["labels"] = lbls
	}
	obj := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": group + "/" + version,
			"kind":       kind,
			"metadata":   metadata,
			"spec":       spec,
		},
	}
	created, err := c.dynClient.Resource(gvr).Create(ctx, obj, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("creating %s/%s: %w", resource, name, err)
	}
	return created, nil
}

// DeleteClusterCR deletes a cluster-scoped custom resource by name.
func (c *Client) DeleteClusterCR(ctx context.Context, group, version, resource, name string) error {
	if c.dynClient == nil {
		return fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	err := c.dynClient.Resource(gvr).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting %s/%s: %w", resource, name, err)
	}
	return nil
}

// WatchCR returns a channel of watch events across all namespaces for a custom resource type.
func (c *Client) WatchCR(ctx context.Context, group, version, resource string) (<-chan types.WatchEvent, error) {
	if c.dynClient == nil {
		return nil, fmt.Errorf("kubernetes client not connected")
	}
	gvr := schema.GroupVersionResource{Group: group, Version: version, Resource: resource}
	watcher, err := c.dynClient.Resource(gvr).Namespace("").Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("watching %s: %w", resource, err)
	}

	ch := make(chan types.WatchEvent, 16)
	go func() {
		defer close(ch)
		defer watcher.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-watcher.ResultChan():
				if !ok {
					return
				}
				var eventType string
				switch event.Type {
				case watch.Added:
					eventType = "ADDED"
				case watch.Modified:
					eventType = "MODIFIED"
				case watch.Deleted:
					eventType = "DELETED"
				default:
					continue
				}
				select {
				case ch <- types.WatchEvent{Type: eventType, Object: event.Object}:
				default:
					slog.Warn("dropping watch event for slow consumer", "type", eventType)
				}
			}
		}
	}()

	return ch, nil
}

