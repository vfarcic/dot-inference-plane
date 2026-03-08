import { useState, useEffect } from 'react';
import { apiFetch } from '@/api/client';
import type { SchemaField, SchemaResponse } from '@/types/cluster';

export function useModelSchema() {
  const [schema, setSchema] = useState<SchemaField[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    apiFetch<SchemaResponse>('/schemas/inference.devopstoolkit.ai/v1alpha1/llminferences')
      .then((data) => setSchema(data.fields))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  return { schema, loading, error };
}
