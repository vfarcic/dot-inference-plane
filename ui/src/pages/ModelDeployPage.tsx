import { useState, useMemo } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useCatalogDetail } from '@/hooks/useCatalogDetail';
import { useModelSchema } from '@/hooks/useModelSchema';
import { useNamespaces } from '@/hooks/useNamespaces';
import { useCompositions } from '@/hooks/useCompositions';
import { useClusters } from '@/hooks/useClusters';
import DynamicForm from '@/components/clusters/DynamicForm';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { apiFetch } from '@/api/client';
import { flatToNested } from '@/lib/formUtils';

function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GiB`;
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`;
  return `${bytes} B`;
}

export default function ModelDeployPage() {
  const navigate = useNavigate();
  const params = useParams();
  const modelId = params['*'] || '';

  const { detail, loading: detailLoading, error: detailError } = useCatalogDetail(modelId);
  const { schema, loading: schemaLoading, error: schemaError } = useModelSchema();
  const { namespaces, loading: nsLoading, error: nsError } = useNamespaces();
  const { compositions, loading: compLoading, error: compError } = useCompositions(
    'inference.devopstoolkit.ai', 'v1alpha1', 'LLMInference'
  );
  const { clusters } = useClusters();

  const [name, setName] = useState('');
  const [namespace, setNamespace] = useState('');
  const [composition, setComposition] = useState('');
  const [values, setValues] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Get the primary VRAM estimate (prefer BF16/FP16)
  const primaryEstimate = useMemo(() => {
    if (!detail?.vramEstimates?.length) return null;
    const preferred = detail.vramEstimates.find(
      (e) => e.dtype === 'BF16' || e.dtype === 'F16' || e.dtype === 'FP16'
    );
    return preferred || detail.vramEstimates[0];
  }, [detail]);

  // Pre-populate model field and GPU suggestion
  const effectiveValues = useMemo(() => {
    const v = { ...values };
    if (modelId && !v['model']) {
      v['model'] = modelId;
    }
    if (primaryEstimate && !v['gpu']) {
      v['gpu'] = String(primaryEstimate.suggestedGpuCount);
    }
    return v;
  }, [values, modelId, primaryEstimate]);

  // Filter clusters that have enough GPU capacity
  const availableClusters = useMemo(() => {
    if (!primaryEstimate) return clusters;
    return clusters.filter((cluster) => {
      const gpuSpec = cluster.spec?.gpu;
      if (typeof gpuSpec === 'number') {
        return gpuSpec >= primaryEstimate.suggestedGpuCount;
      }
      return true; // include if GPU info unknown
    });
  }, [clusters, primaryEstimate]);

  const loading = detailLoading || schemaLoading || nsLoading || compLoading;
  const loadError = detailError || schemaError || nsError || compError;

  const handleChange = (key: string, value: string) => {
    setValues((prev) => ({ ...prev, [key]: value }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) {
      setError('Name is required');
      return;
    }
    if (!namespace) {
      setError('Namespace is required');
      return;
    }

    setSubmitting(true);
    setError(null);

    try {
      const spec = flatToNested(effectiveValues, schema);
      await apiFetch('/models', {
        method: 'POST',
        body: JSON.stringify({ name: name.trim(), namespace, composition, spec }),
      });
      navigate('/models');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to deploy model');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="p-6 max-w-2xl space-y-6">
      <div className="flex items-center gap-4">
        <Button variant="outline" size="sm" onClick={() => navigate(-1)}>
          Back
        </Button>
        <h1 className="text-2xl font-bold">Deploy Model</h1>
      </div>

      {loadError && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          Failed to load: {loadError}
        </div>
      )}

      {loading && <p className="text-muted-foreground">Loading...</p>}

      {!loading && detail && (
        <>
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                {detail.id}
                {detail.pipelineTag && (
                  <Badge variant="outline">{detail.pipelineTag}</Badge>
                )}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-2 text-sm">
              {detail.architectures && detail.architectures.length > 0 && (
                <div>
                  <span className="font-medium">Architecture:</span>{' '}
                  {detail.architectures.join(', ')}
                </div>
              )}
              {detail.safetensorsTotal != null && detail.safetensorsTotal > 0 && (
                <div>
                  <span className="font-medium">Parameters:</span>{' '}
                  {(detail.safetensorsTotal / 1e9).toFixed(1)}B
                </div>
              )}
              {detail.usedStorage != null && detail.usedStorage > 0 && (
                <div>
                  <span className="font-medium">Storage:</span>{' '}
                  {formatBytes(detail.usedStorage)}
                </div>
              )}
              {primaryEstimate && (
                <div className="rounded-lg bg-muted p-3 space-y-1">
                  <div className="font-medium">Estimated VRAM ({primaryEstimate.dtype})</div>
                  <div>{primaryEstimate.gib} GiB</div>
                  <div>Suggested GPUs: {primaryEstimate.suggestedGpuCount}</div>
                </div>
              )}
            </CardContent>
          </Card>

          <form onSubmit={handleSubmit} className="space-y-6">
            <div className="space-y-1">
              <label className="text-sm font-medium" htmlFor="model-namespace">
                Namespace <span className="text-destructive">*</span>
              </label>
              <Select
                id="model-namespace"
                value={namespace}
                onChange={(e) => setNamespace(e.target.value)}
              >
                <option value="">Select namespace...</option>
                {namespaces.map((ns) => (
                  <option key={ns} value={ns}>
                    {ns}
                  </option>
                ))}
              </Select>
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium" htmlFor="model-name">
                Name <span className="text-destructive">*</span>
              </label>
              <Input
                id="model-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="my-llm-deployment"
              />
            </div>

            {compositions.length > 0 && (
              <div className="space-y-1">
                <label className="text-sm font-medium" htmlFor="model-composition">
                  Composition
                </label>
                <Select
                  id="model-composition"
                  value={composition}
                  onChange={(e) => setComposition(e.target.value)}
                >
                  <option value="">Select composition...</option>
                  {compositions.map((comp) => (
                    <option key={comp} value={comp}>
                      {comp}
                    </option>
                  ))}
                </Select>
              </div>
            )}

            {availableClusters.length > 0 && (
              <div className="space-y-1">
                <label className="text-sm font-medium">Available Clusters</label>
                <div className="text-xs text-muted-foreground mb-1">
                  Select a cluster&apos;s providerConfigName to target it
                </div>
                <div className="grid gap-2">
                  {availableClusters.map((cluster) => (
                    <div
                      key={`${cluster.namespace}/${cluster.name}`}
                      className="flex items-center justify-between rounded-lg border p-2 text-sm cursor-pointer hover:bg-muted"
                      onClick={() => handleChange('providerConfigName', cluster.name)}
                    >
                      <span>{cluster.name} ({cluster.namespace})</span>
                      <Badge variant={cluster.ready ? 'default' : 'secondary'}>
                        {cluster.ready ? 'Ready' : 'Pending'}
                      </Badge>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <DynamicForm fields={schema} values={effectiveValues} onChange={handleChange} />

            {error && (
              <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
                {error}
              </div>
            )}

            <div className="flex gap-2">
              <Button type="submit" disabled={submitting}>
                {submitting ? 'Deploying...' : 'Deploy Model'}
              </Button>
              <Button type="button" variant="outline" onClick={() => navigate(-1)}>
                Cancel
              </Button>
            </div>
          </form>
        </>
      )}
    </div>
  );
}
