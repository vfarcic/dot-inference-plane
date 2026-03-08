import type { SchemaField } from '@/types/cluster';

/**
 * Converts a flat dot-notation map to a nested object with proper types
 * based on the schema. Booleans become true/false, integers become numbers, etc.
 */
export function flatToNested(
  flat: Record<string, string>,
  schema: SchemaField[]
): Record<string, unknown> {
  const result: Record<string, unknown> = {};

  for (const [key, value] of Object.entries(flat)) {
    if (value === '') continue; // skip empty values

    const parts = key.split('.');
    let current: Record<string, unknown> = result;

    for (let i = 0; i < parts.length - 1; i++) {
      if (!(parts[i] in current) || typeof current[parts[i]] !== 'object') {
        current[parts[i]] = {};
      }
      current = current[parts[i]] as Record<string, unknown>;
    }

    const fieldType = resolveFieldType(parts, schema);
    current[parts[parts.length - 1]] = coerceValue(value, fieldType);
  }

  return result;
}

function resolveFieldType(parts: string[], fields: SchemaField[]): string {
  let current = fields;
  for (let i = 0; i < parts.length; i++) {
    const field = current.find((f) => f.name === parts[i]);
    if (!field) return 'string';
    if (i === parts.length - 1) return field.type;
    if (field.properties) {
      current = field.properties;
    } else {
      return 'string';
    }
  }
  return 'string';
}

function coerceValue(value: string, type: string): unknown {
  switch (type) {
    case 'boolean':
      return value === 'true';
    case 'integer':
      return parseInt(value, 10);
    case 'number':
      return parseFloat(value);
    case 'array':
      try {
        return JSON.parse(value);
      } catch {
        return value.split(',').map((s) => s.trim());
      }
    default:
      return value;
  }
}
