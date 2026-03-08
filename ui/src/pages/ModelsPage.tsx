import { useNavigate } from 'react-router-dom';
import { useModels } from '@/hooks/useModels';
import { useSSE } from '@/hooks/useSSE';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { apiFetch } from '@/api/client';

export default function ModelsPage() {
  const navigate = useNavigate();
  const { models, loading, error, refetch } = useModels();

  useSSE({
    onEvent: (eventType) => {
      if (eventType === 'model') refetch();
    },
  });

  const handleDelete = async (namespace: string, name: string) => {
    if (!confirm(`Delete model "${name}" in namespace "${namespace}"?`)) return;
    try {
      await apiFetch(`/models/${namespace}/${name}`, { method: 'DELETE' });
      refetch();
    } catch {
      // apiFetch handles auth errors
    }
  };

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Models</h1>
        <Button onClick={() => navigate('/catalog')}>Deploy from Catalog</Button>
      </div>

      {error && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      )}

      {loading && <p className="text-muted-foreground">Loading models...</p>}

      {!loading && models.length === 0 && !error && (
        <p className="text-muted-foreground">No models deployed. Browse the catalog to deploy one.</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {models.map((model) => (
          <Card
            key={`${model.namespace}/${model.name}`}
            className="cursor-pointer transition-shadow hover:shadow-md"
            onClick={() => navigate(`/models/${model.namespace}/${model.name}`)}
          >
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span className="truncate">{model.name}</span>
                <Badge variant={model.ready ? 'default' : 'secondary'}>
                  {model.ready ? 'Ready' : 'Pending'}
                </Badge>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-1 text-sm text-muted-foreground">
                <div>Namespace: {model.namespace}</div>
                {typeof model.spec?.model === 'string' && (
                  <div className="truncate">Model: {model.spec.model}</div>
                )}
                <div className="flex items-center justify-between">
                  <span>Created: {new Date(model.createdAt).toLocaleDateString()}</span>
                  <Button
                    variant="destructive"
                    size="xs"
                    onClick={(e) => {
                      e.stopPropagation();
                      handleDelete(model.namespace, model.name);
                    }}
                  >
                    Delete
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
