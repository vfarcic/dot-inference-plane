import { Input } from '@/components/ui/input';
import { Select } from '@/components/ui/select';
import type { SchemaField } from '@/types/cluster';

interface DynamicFormProps {
  fields: SchemaField[];
  values: Record<string, string>;
  onChange: (key: string, value: string) => void;
  prefix?: string;
}

export default function DynamicForm({ fields, values, onChange, prefix = '' }: DynamicFormProps) {
  return (
    <div className="space-y-4">
      {fields.map((field) => {
        const key = prefix ? `${prefix}.${field.name}` : field.name;

        if (field.type === 'object' && field.properties && field.properties.length > 0) {
          return (
            <fieldset key={key} className="rounded-lg border p-4 space-y-3">
              <legend className="px-2 text-sm font-medium text-muted-foreground">
                {field.name}
                {field.description && (
                  <span className="ml-2 font-normal text-xs">{field.description}</span>
                )}
              </legend>
              <DynamicForm
                fields={field.properties}
                values={values}
                onChange={onChange}
                prefix={key}
              />
            </fieldset>
          );
        }

        if (field.enum && field.enum.length > 0) {
          return (
            <div key={key} className="space-y-1">
              <label className="text-sm font-medium" htmlFor={key}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
              </label>
              {field.description && (
                <p className="text-xs text-muted-foreground">{field.description}</p>
              )}
              <Select
                id={key}
                value={values[key] ?? ''}
                onChange={(e) => onChange(key, e.target.value)}
              >
                <option value="">Select...</option>
                {field.enum.map((opt) => (
                  <option key={opt} value={opt}>
                    {opt}
                  </option>
                ))}
              </Select>
            </div>
          );
        }

        if (field.type === 'boolean') {
          return (
            <div key={key} className="flex items-center gap-2">
              <input
                type="checkbox"
                id={key}
                checked={values[key] === 'true'}
                onChange={(e) => onChange(key, String(e.target.checked))}
                className="h-4 w-4 rounded border-input"
              />
              <label className="text-sm font-medium" htmlFor={key}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
              </label>
              {field.description && (
                <span className="text-xs text-muted-foreground">{field.description}</span>
              )}
            </div>
          );
        }

        return (
          <div key={key} className="space-y-1">
            <label className="text-sm font-medium" htmlFor={key}>
              {field.name}
              {field.required && <span className="text-destructive ml-1">*</span>}
            </label>
            {field.description && (
              <p className="text-xs text-muted-foreground">{field.description}</p>
            )}
            <Input
              id={key}
              type={field.type === 'integer' || field.type === 'number' ? 'number' : 'text'}
              value={values[key] ?? ''}
              onChange={(e) => onChange(key, e.target.value)}
              placeholder={field.default ? String(field.default) : undefined}
            />
          </div>
        );
      })}
    </div>
  );
}
