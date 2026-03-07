import { useNavigate } from 'react-router-dom';
import type { Model } from '@/types/catalog';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';

function formatNumber(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

export default function ModelCard({ model }: { model: Model }) {
  const navigate = useNavigate();

  return (
    <Card
      className="cursor-pointer transition-shadow hover:shadow-lg"
      onClick={() => navigate(`/catalog/${model.id}`)}
    >
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="text-base">{model.id}</CardTitle>
          {model.pipelineTag && (
            <Badge variant="outline">{model.pipelineTag}</Badge>
          )}
        </div>
        <p className="text-sm text-muted-foreground">{model.author}</p>
      </CardHeader>
      <CardContent>
        <div className="flex gap-3 text-xs text-muted-foreground">
          <span>Downloads: {formatNumber(model.downloads)}</span>
          <span>&middot;</span>
          <span>Likes: {formatNumber(model.likes)}</span>
        </div>
      </CardContent>
    </Card>
  );
}
