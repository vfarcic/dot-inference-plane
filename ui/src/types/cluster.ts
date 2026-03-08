export interface SchemaField {
  name: string;
  type: string;
  description?: string;
  required: boolean;
  enum?: string[];
  default?: unknown;
  properties?: SchemaField[];
  items?: SchemaField;
}

export interface SchemaResponse {
  group: string;
  version: string;
  resource: string;
  fields: SchemaField[];
}

export interface ClusterCondition {
  type: string;
  status: string;
  lastTransitionTime?: string;
  reason?: string;
  message?: string;
}

export interface Cluster {
  name: string;
  namespace: string;
  spec: Record<string, unknown>;
  conditions: ClusterCondition[];
  ready: boolean;
  createdAt: string;
}

export interface SSEEvent {
  type: string;
  object: unknown;
}

export interface ProviderCondition {
  type: string;
  status: string;
  lastTransitionTime?: string;
  reason?: string;
  message?: string;
}

export interface Provider {
  name: string;
  type: string;
  conditions: ProviderCondition[];
  ready: boolean;
  createdAt: string;
}
