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
