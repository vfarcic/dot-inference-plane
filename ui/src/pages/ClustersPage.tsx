import { useNavigate } from 'react-router-dom';
import { useClusters } from '@/hooks/useClusters';
import { useSSE } from '@/hooks/useSSE';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { apiFetch } from '@/api/client';

export default function ClustersPage() {
  const navigate = useNavigate();
  const { clusters, loading, error, refetch } = useClusters();

  useSSE({
    onEvent: () => {
      refetch();
    },
  });

  const handleDelete = async (namespace: string, name: string) => {
    if (!confirm(`Delete cluster "${name}" in namespace "${namespace}"?`)) return;
    try {
      await apiFetch(`/clusters/${namespace}/${name}`, { method: 'DELETE' });
      refetch();
    } catch {
      // apiFetch handles auth errors
    }
  };

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Clusters</h1>
        <Button onClick={() => navigate('/clusters/new')}>New Cluster</Button>
      </div>

      {error && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      )}

      {loading && <p className="text-muted-foreground">Loading clusters...</p>}

      {!loading && clusters.length === 0 && !error && (
        <p className="text-muted-foreground">No clusters found. Create one to get started.</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {clusters.map((cluster) => (
          <Card
            key={`${cluster.namespace}/${cluster.name}`}
            className="cursor-pointer transition-shadow hover:shadow-md"
            onClick={() => navigate(`/clusters/${cluster.namespace}/${cluster.name}`)}
          >
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span className="truncate">{cluster.name}</span>
                <Badge variant={cluster.ready ? 'default' : 'secondary'}>
                  {cluster.ready ? 'Ready' : 'Pending'}
                </Badge>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-1 text-sm text-muted-foreground">
                <div className="flex items-center justify-between">
                  <span>Namespace: {cluster.namespace}</span>
                  <Button
                    variant="destructive"
                    size="xs"
                    onClick={(e) => {
                      e.stopPropagation();
                      handleDelete(cluster.namespace, cluster.name);
                    }}
                  >
                    Delete
                  </Button>
                </div>
                <div>Created: {new Date(cluster.createdAt).toLocaleDateString()}</div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
