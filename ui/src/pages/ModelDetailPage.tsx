import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { apiFetch } from '@/api/client';
import { useSSE } from '@/hooks/useSSE';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { DeployedModel } from '@/types/model';

export default function ModelDetailPage() {
  const { namespace, name } = useParams<{ namespace: string; name: string }>();
  const navigate = useNavigate();
  const [model, setModel] = useState<DeployedModel | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchModel = () => {
    if (!namespace || !name) return;
    setLoading(true);
    apiFetch<DeployedModel>(`/models/${namespace}/${name}`)
      .then(setModel)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    fetchModel();
  }, [namespace, name]);

  useSSE({
    onEvent: (eventType) => {
      if (eventType === 'model') fetchModel();
    },
  });

  if (loading) return <div className="p-6 text-muted-foreground">Loading...</div>;
  if (error) {
    return (
      <div className="p-6 space-y-4">
        <Button variant="outline" size="sm" onClick={() => navigate('/models')}>
          Back
        </Button>
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      </div>
    );
  }
  if (!model) return null;

  const modelId = model.spec?.model ? String(model.spec.model) : '';
  const ingressHost = model.spec?.ingressHost ? String(model.spec.ingressHost) : '';

  return (
    <div className="p-6 space-y-6 max-w-3xl">
      <div className="flex items-center gap-4">
        <Button variant="outline" size="sm" onClick={() => navigate('/models')}>
          Back
        </Button>
        <h1 className="text-2xl font-bold">{model.name}</h1>
        <Badge variant={model.ready ? 'default' : 'secondary'}>
          {model.ready ? 'Ready' : 'Pending'}
        </Badge>
      </div>

      <p className="text-sm text-muted-foreground">Namespace: {model.namespace}</p>

      <Card>
        <CardHeader>
          <CardTitle>Spec</CardTitle>
        </CardHeader>
        <CardContent>
          <pre className="rounded-lg bg-muted p-4 text-sm overflow-auto">
            {JSON.stringify(model.spec, null, 2)}
          </pre>
        </CardContent>
      </Card>

      {model.ready && ingressHost && (
        <Card>
          <CardHeader>
            <CardTitle>OpenAI-Compatible API</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="text-sm">
              <span className="font-medium">Endpoint:</span>{' '}
              <code className="rounded bg-muted px-1.5 py-0.5">
                https://{ingressHost}/v1
              </code>
            </div>
            <div className="text-sm font-medium">Usage example:</div>
            <pre className="rounded-lg bg-muted p-4 text-sm overflow-auto">
{`curl https://${ingressHost}/v1/chat/completions \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "${modelId}",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'`}
            </pre>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle>Conditions</CardTitle>
        </CardHeader>
        <CardContent>
          {(!model.conditions || model.conditions.length === 0) ? (
            <p className="text-sm text-muted-foreground">No conditions reported yet.</p>
          ) : (
            <div className="space-y-3">
              {model.conditions.map((cond, i) => (
                <div key={i} className="flex items-start gap-3 rounded-lg border p-3 text-sm">
                  <Badge variant={cond.status === 'True' ? 'default' : 'secondary'} className="mt-0.5">
                    {cond.type}
                  </Badge>
                  <div className="space-y-1">
                    <p>
                      <span className="font-medium">Status:</span> {cond.status}
                      {cond.reason && <span className="ml-2 text-muted-foreground">({cond.reason})</span>}
                    </p>
                    {cond.message && <p className="text-muted-foreground">{cond.message}</p>}
                    {cond.lastTransitionTime && (
                      <p className="text-xs text-muted-foreground">
                        {new Date(cond.lastTransitionTime).toLocaleString()}
                      </p>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <p className="text-sm text-muted-foreground">
        Created: {new Date(model.createdAt).toLocaleString()}
      </p>
    </div>
  );
}
