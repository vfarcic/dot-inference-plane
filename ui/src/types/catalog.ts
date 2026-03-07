export interface GPUConfig {
  gpu: string;
  vram: string;
  count: number;
  quantization: string;
}

export interface Model {
  id: string;
  name: string;
  provider: string;
  category: string;
  params: string;
  license: string;
  useCase: string;
  gpuConfigs: GPUConfig[];
}
