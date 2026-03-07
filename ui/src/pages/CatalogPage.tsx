import { useState, useEffect } from 'react';
import { useCatalog } from '@/hooks/useCatalog';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import ModelCard from '@/components/catalog/ModelCard';

const SORT_OPTIONS = [
  { value: 'trendingScore', label: 'Trending' },
  { value: 'downloads', label: 'Downloads' },
  { value: 'likes', label: 'Likes' },
] as const;

const PIPELINE_TAGS = [
  { value: '', label: 'All' },
  { value: 'text-generation', label: 'Text Generation' },
  { value: 'text-to-image', label: 'Text to Image' },
  { value: 'text2text-generation', label: 'Text2Text' },
  { value: 'feature-extraction', label: 'Embedding' },
  { value: 'image-text-to-text', label: 'Vision' },
] as const;

const PAGE_SIZE = 20;

export default function CatalogPage() {
  const [search, setSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [sort, setSort] = useState('trendingScore');
  const [filter, setFilter] = useState('');
  const [offset, setOffset] = useState(0);

  // Debounce search input
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(search);
      setOffset(0);
    }, 400);
    return () => clearTimeout(timer);
  }, [search]);

  const { models, total, loading, error } = useCatalog({
    search: debouncedSearch,
    sort,
    limit: PAGE_SIZE,
    offset,
    filter,
  });

  const handleSortChange = (value: string) => {
    setSort(value);
    setOffset(0);
  };

  const handleFilterChange = (value: string) => {
    setFilter(value);
    setOffset(0);
  };

  return (
    <div className="space-y-6 p-6">
      <h1 className="text-2xl font-bold">Model Catalog</h1>

      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        <Input
          placeholder="Search models..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="sm:max-w-xs"
        />
        <div className="flex gap-2">
          {SORT_OPTIONS.map((opt) => (
            <Button
              key={opt.value}
              variant={sort === opt.value ? 'default' : 'outline'}
              size="sm"
              onClick={() => handleSortChange(opt.value)}
            >
              {opt.label}
            </Button>
          ))}
        </div>
      </div>

      <div className="flex flex-wrap gap-2">
        {PIPELINE_TAGS.map((tag) => (
          <Button
            key={tag.value}
            variant={filter === tag.value ? 'default' : 'outline'}
            size="sm"
            onClick={() => handleFilterChange(tag.value)}
          >
            {tag.label}
          </Button>
        ))}
      </div>

      {loading ? (
        <div className="text-muted-foreground">Loading catalog...</div>
      ) : error ? (
        <div className="text-destructive">Error: {error}</div>
      ) : models.length === 0 ? (
        <p className="text-muted-foreground">No models match your filters.</p>
      ) : (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {models.map((model) => (
              <ModelCard key={model.id} model={model} />
            ))}
          </div>

          <div className="flex items-center justify-between">
            <p className="text-sm text-muted-foreground">
              Showing {offset + 1}–{offset + models.length} of {total}
            </p>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={offset === 0}
                onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
              >
                Previous
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={models.length < PAGE_SIZE}
                onClick={() => setOffset(offset + PAGE_SIZE)}
              >
                Next
              </Button>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
