import type { VRAMEstimate } from './model';

export interface Model {
  id: string;
  author: string;
  pipelineTag: string;
  downloads: number;
  likes: number;
  tags: string[];
  lastModified: string;
}

export interface CatalogResponse {
  models: Model[];
  total: number;
}

export interface ModelDetail extends Model {
  safetensorsParameters?: Record<string, number>;
  safetensorsTotal?: number;
  usedStorage?: number;
  architectures?: string[];
  vramEstimates?: VRAMEstimate[];
}
