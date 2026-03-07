import { useParams, useNavigate } from 'react-router-dom';
import { useCatalog } from '@/hooks/useCatalog';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';

export default function CatalogDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { models, loading } = useCatalog();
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
          <h1 className="text-2xl font-bold">{model.name}</h1>
          <p className="text-muted-foreground">{model.provider}</p>
        </div>
        <Badge variant="outline" className="ml-auto">
          {model.category}
        </Badge>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Details</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-2 text-sm sm:grid-cols-2">
          <div>
            <span className="font-medium">Parameters:</span> {model.params}
          </div>
          <div>
            <span className="font-medium">License:</span> {model.license}
          </div>
          <div className="sm:col-span-2">
            <span className="font-medium">Use Case:</span> {model.useCase}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>GPU Recommendations</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>GPU</TableHead>
                <TableHead>VRAM</TableHead>
                <TableHead>Count</TableHead>
                <TableHead>Quantization</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {model.gpuConfigs.map((gc, i) => (
                <TableRow key={i}>
                  <TableCell className="font-medium">{gc.gpu}</TableCell>
                  <TableCell>{gc.vram}</TableCell>
                  <TableCell>{gc.count}</TableCell>
                  <TableCell>{gc.quantization}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Button disabled>Deploy (coming soon)</Button>
    </div>
  );
}
