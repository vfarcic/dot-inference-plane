import { useLocation, useNavigate } from 'react-router-dom';
import { useCatalogDetail } from '@/hooks/useCatalogDetail';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

function formatNumber(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GiB`;
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`;
  return `${bytes} B`;
}

export default function CatalogDetailPage() {
  const location = useLocation();
  const id = location.pathname.replace('/catalog/', '');
  const { detail: model, loading, error } = useCatalogDetail(id);
  const navigate = useNavigate();

  if (loading) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  if (error || !model) {
    return (
      <div className="space-y-4 p-6">
        <p className="text-destructive">{error || 'Model not found.'}</p>
        <Button variant="outline" onClick={() => navigate('/catalog')}>
          Back to catalog
        </Button>
      </div>
    );
  }

  const primaryEstimate = model.vramEstimates?.find(
    (e) => e.dtype === 'BF16' || e.dtype === 'F16' || e.dtype === 'FP16'
  ) || model.vramEstimates?.[0];

  return (
    <div className="space-y-6 p-6">
      <Button variant="outline" size="sm" onClick={() => navigate('/catalog')}>
        &larr; Back to catalog
      </Button>

      <div className="flex items-start gap-4">
        <div>
          <h1 className="text-2xl font-bold">{model.id}</h1>
          <p className="text-muted-foreground">{model.author}</p>
        </div>
        {model.pipelineTag && (
          <Badge variant="outline" className="ml-auto">
            {model.pipelineTag}
          </Badge>
        )}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Details</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-2 text-sm sm:grid-cols-2">
          <div>
            <span className="font-medium">Downloads:</span> {formatNumber(model.downloads)}
          </div>
          <div>
            <span className="font-medium">Likes:</span> {formatNumber(model.likes)}
          </div>
          <div>
            <span className="font-medium">Last Modified:</span>{' '}
            {new Date(model.lastModified).toLocaleDateString()}
          </div>
          {model.architectures && model.architectures.length > 0 && (
            <div>
              <span className="font-medium">Architecture:</span>{' '}
              {model.architectures.join(', ')}
            </div>
          )}
          {model.safetensorsTotal != null && model.safetensorsTotal > 0 && (
            <div>
              <span className="font-medium">Parameters:</span>{' '}
              {(model.safetensorsTotal / 1e9).toFixed(1)}B
            </div>
          )}
          {model.usedStorage != null && model.usedStorage > 0 && (
            <div>
              <span className="font-medium">Storage:</span>{' '}
              {formatBytes(model.usedStorage)}
            </div>
          )}
        </CardContent>
      </Card>

      {primaryEstimate && (
        <Card>
          <CardHeader>
            <CardTitle>VRAM Estimate</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-2 text-sm sm:grid-cols-2">
            <div>
              <span className="font-medium">Dtype:</span> {primaryEstimate.dtype}
            </div>
            <div>
              <span className="font-medium">VRAM:</span> {primaryEstimate.gib} GiB
            </div>
            <div>
              <span className="font-medium">Suggested GPUs:</span>{' '}
              {primaryEstimate.suggestedGpuCount}
            </div>
          </CardContent>
        </Card>
      )}

      {model.tags.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {model.tags.map((tag) => (
            <Badge key={tag} variant="secondary">
              {tag}
            </Badge>
          ))}
        </div>
      )}

      <Button onClick={() => navigate(`/models/deploy/${model.id}`)}>
        Deploy
      </Button>
    </div>
  );
}
