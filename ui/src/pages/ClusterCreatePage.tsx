import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useClusterSchema } from '@/hooks/useClusterSchema';
import { useNamespaces } from '@/hooks/useNamespaces';
import { useCompositions } from '@/hooks/useCompositions';
import DynamicForm from '@/components/clusters/DynamicForm';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import { apiFetch } from '@/api/client';
import { flatToNested } from '@/lib/formUtils';

export default function ClusterCreatePage() {
  const navigate = useNavigate();
  const { schema, loading: schemaLoading, error: schemaError } = useClusterSchema();
  const { namespaces, loading: nsLoading, error: nsError } = useNamespaces();
  const { compositions, loading: compLoading, error: compError } = useCompositions(
    'devopstoolkit.ai', 'v2', 'Cluster'
  );
  const [name, setName] = useState('');
  const [namespace, setNamespace] = useState('');
  const [composition, setComposition] = useState('');
  const [values, setValues] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loading = schemaLoading || nsLoading || compLoading;
  const loadError = schemaError || nsError || compError;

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
    if (!composition) {
      setError('Composition is required');
      return;
    }

    setSubmitting(true);
    setError(null);

    try {
      const spec = flatToNested(values, schema);
      await apiFetch('/clusters', {
        method: 'POST',
        body: JSON.stringify({ name: name.trim(), namespace, composition, spec }),
      });
      navigate('/clusters');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create cluster');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="p-6 max-w-2xl space-y-6">
      <div className="flex items-center gap-4">
        <Button variant="outline" size="sm" onClick={() => navigate('/clusters')}>
          Back
        </Button>
        <h1 className="text-2xl font-bold">New Cluster</h1>
      </div>

      {loadError && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          Failed to load: {loadError}
        </div>
      )}

      {loading && <p className="text-muted-foreground">Loading...</p>}

      {!loading && !loadError && (
        <form onSubmit={handleSubmit} className="space-y-6">
          <div className="space-y-1">
            <label className="text-sm font-medium" htmlFor="cluster-namespace">
              Namespace <span className="text-destructive">*</span>
            </label>
            <Select
              id="cluster-namespace"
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
            <label className="text-sm font-medium" htmlFor="cluster-name">
              Name <span className="text-destructive">*</span>
            </label>
            <Input
              id="cluster-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="my-cluster"
            />
          </div>

          <div className="space-y-1">
            <label className="text-sm font-medium" htmlFor="cluster-composition">
              Composition <span className="text-destructive">*</span>
            </label>
            <Select
              id="cluster-composition"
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

          <DynamicForm fields={schema} values={values} onChange={handleChange} />

          {error && (
            <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
              {error}
            </div>
          )}

          <div className="flex gap-2">
            <Button type="submit" disabled={submitting}>
              {submitting ? 'Creating...' : 'Create Cluster'}
            </Button>
            <Button type="button" variant="outline" onClick={() => navigate('/clusters')}>
              Cancel
            </Button>
          </div>
        </form>
      )}
    </div>
  );
}
