import { useNavigate } from 'react-router-dom';
import type { Model } from '@/types/catalog';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';

const categoryColors: Record<string, string> = {
  chat: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
  code: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
  embedding: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200',
  vision: 'bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200',
};

export default function ModelCard({ model }: { model: Model }) {
  const navigate = useNavigate();

  return (
    <Card
      className="cursor-pointer transition-shadow hover:shadow-lg"
      onClick={() => navigate(`/catalog/${model.id}`)}
    >
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="text-base">{model.name}</CardTitle>
          <Badge variant="outline" className={categoryColors[model.category] ?? ''}>
            {model.category}
          </Badge>
        </div>
        <p className="text-sm text-muted-foreground">{model.provider}</p>
      </CardHeader>
      <CardContent className="space-y-2">
        <p className="text-sm">{model.useCase}</p>
        <div className="flex gap-2 text-xs text-muted-foreground">
          <span>{model.params}</span>
          <span>&middot;</span>
          <span>{model.license}</span>
        </div>
      </CardContent>
    </Card>
  );
}
