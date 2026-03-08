export interface ModelCondition {
  type: string;
  status: string;
  lastTransitionTime?: string;
  reason?: string;
  message?: string;
}

export interface DeployedModel {
  name: string;
  namespace: string;
  spec: Record<string, unknown>;
  conditions: ModelCondition[];
  ready: boolean;
  createdAt: string;
}

export interface VRAMEstimate {
  bytes: number;
  gib: number;
  suggestedGpuCount: number;
  dtype: string;
}
