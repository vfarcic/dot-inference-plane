import { useLocation, useNavigate } from 'react-router-dom';
import { useCatalog } from '@/hooks/useCatalog';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

function formatNumber(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

export default function CatalogDetailPage() {
  const location = useLocation();
  const id = location.pathname.replace('/catalog/', '');
  const { models, loading } = useCatalog({ search: id, limit: 50 });
  const navigate = useNavigate();

  if (loading) {
    return <div className="p-6 text-muted-foreground">Loading...</div>;
  }

  const model = models.find((m) => m.id === id);
  if (!model) {
    return (
      <div className="space-y-4 p-6">
        <p className="text-destructive">Model not found.</p>
        <Button variant="outline" onClick={() => navigate('/catalog')}>
          Back to catalog
        </Button>
      </div>
    );
  }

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
        </CardContent>
      </Card>

      {model.tags.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {model.tags.map((tag) => (
            <Badge key={tag} variant="secondary">
              {tag}
            </Badge>
          ))}
        </div>
      )}

      <Button disabled>Deploy (coming soon)</Button>
    </div>
  );
}
