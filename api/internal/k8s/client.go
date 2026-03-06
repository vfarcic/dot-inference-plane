package k8s

import (
	"context"
	"fmt"
	"log/slog"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client wraps a Kubernetes clientset and provides helper methods
// for the dot-inference-plane API server.
type Client struct {
	clientset kubernetes.Interface
	connected bool
}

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
			return &Client{connected: false}, nil
		}
	}

	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create kubernetes client: %w", err)
	}

	return &Client{clientset: cs, connected: true}, nil
}

// Clientset returns the underlying Kubernetes clientset.
func (c *Client) Clientset() kubernetes.Interface {
	return c.clientset
}

// IsConnected returns whether the client successfully connected to the
// cluster at startup.
func (c *Client) IsConnected() bool {
	return c.connected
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
