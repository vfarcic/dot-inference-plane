import { useState } from 'react';
import { useProviders } from '@/hooks/useProviders';
import { useSSE } from '@/hooks/useSSE';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { apiFetch } from '@/api/client';

const providerTypes = ['aws', 'gcp', 'azure'] as const;
type ProviderType = (typeof providerTypes)[number];

export default function ProvidersPage() {
  const { providers, loading, error, refetch } = useProviders();
  const [showForm, setShowForm] = useState(false);
  const [formType, setFormType] = useState<ProviderType>('aws');
  const [formName, setFormName] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  // AWS fields
  const [awsAccessKeyId, setAwsAccessKeyId] = useState('');
  const [awsSecretAccessKey, setAwsSecretAccessKey] = useState('');

  // GCP fields
  const [gcpServiceAccountKey, setGcpServiceAccountKey] = useState('');

  // Azure fields
  const [azureClientId, setAzureClientId] = useState('');
  const [azureClientSecret, setAzureClientSecret] = useState('');
  const [azureTenantId, setAzureTenantId] = useState('');
  const [azureSubscriptionId, setAzureSubscriptionId] = useState('');

  useSSE({
    onEvent: (type) => {
      if (type === 'provider') {
        refetch();
      }
    },
  });

  const resetForm = () => {
    setFormName('');
    setFormType('aws');
    setAwsAccessKeyId('');
    setAwsSecretAccessKey('');
    setGcpServiceAccountKey('');
    setAzureClientId('');
    setAzureClientSecret('');
    setAzureTenantId('');
    setAzureSubscriptionId('');
    setFormError(null);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    setSubmitting(true);

    let credentials: Record<string, string> = {};
    switch (formType) {
      case 'aws':
        credentials = { accessKeyId: awsAccessKeyId, secretAccessKey: awsSecretAccessKey };
        break;
      case 'gcp':
        credentials = { serviceAccountKey: gcpServiceAccountKey };
        break;
      case 'azure':
        credentials = {
          clientId: azureClientId,
          clientSecret: azureClientSecret,
          tenantId: azureTenantId,
          subscriptionId: azureSubscriptionId,
        };
        break;
    }

    try {
      await apiFetch('/providers', {
        method: 'POST',
        body: JSON.stringify({ name: formName, type: formType, credentials }),
      });
      resetForm();
      setShowForm(false);
      refetch();
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : 'Failed to create provider');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (name: string) => {
    if (!confirm(`Delete provider "${name}"?`)) return;
    try {
      await apiFetch(`/providers/${name}`, { method: 'DELETE' });
      refetch();
    } catch {
      // apiFetch handles auth errors
    }
  };

  return (
    <div className="p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Providers</h1>
        <Button
          onClick={() => {
            setShowForm(!showForm);
            if (showForm) resetForm();
          }}
        >
          {showForm ? 'Cancel' : 'Connect Provider'}
        </Button>
      </div>

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>Connect a Cloud Provider</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="provider-name">Name</Label>
                <Input
                  id="provider-name"
                  value={formName}
                  onChange={(e) => setFormName(e.target.value)}
                  placeholder="my-provider"
                  required
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="provider-type">Type</Label>
                <select
                  id="provider-type"
                  value={formType}
                  onChange={(e) => setFormType(e.target.value as ProviderType)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                >
                  <option value="aws">AWS</option>
                  <option value="gcp">GCP</option>
                  <option value="azure">Azure</option>
                </select>
              </div>

              {formType === 'aws' && (
                <>
                  <div className="space-y-2">
                    <Label htmlFor="aws-access-key">Access Key ID</Label>
                    <Input
                      id="aws-access-key"
                      value={awsAccessKeyId}
                      onChange={(e) => setAwsAccessKeyId(e.target.value)}
                      required
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="aws-secret-key">Secret Access Key</Label>
                    <Input
                      id="aws-secret-key"
                      type="password"
                      value={awsSecretAccessKey}
                      onChange={(e) => setAwsSecretAccessKey(e.target.value)}
                      required
                    />
                  </div>
                </>
              )}

              {formType === 'gcp' && (
                <div className="space-y-2">
                  <Label htmlFor="gcp-sa-key">Service Account Key (JSON)</Label>
                  <Textarea
                    id="gcp-sa-key"
                    value={gcpServiceAccountKey}
                    onChange={(e) => setGcpServiceAccountKey(e.target.value)}
                    rows={6}
                    placeholder='{"type": "service_account", ...}'
                    required
                  />
                </div>
              )}

              {formType === 'azure' && (
                <>
                  <div className="space-y-2">
                    <Label htmlFor="azure-client-id">Client ID</Label>
                    <Input
                      id="azure-client-id"
                      value={azureClientId}
                      onChange={(e) => setAzureClientId(e.target.value)}
                      required
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="azure-client-secret">Client Secret</Label>
                    <Input
                      id="azure-client-secret"
                      type="password"
                      value={azureClientSecret}
                      onChange={(e) => setAzureClientSecret(e.target.value)}
                      required
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="azure-tenant-id">Tenant ID</Label>
                    <Input
                      id="azure-tenant-id"
                      value={azureTenantId}
                      onChange={(e) => setAzureTenantId(e.target.value)}
                      required
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="azure-subscription-id">Subscription ID</Label>
                    <Input
                      id="azure-subscription-id"
                      value={azureSubscriptionId}
                      onChange={(e) => setAzureSubscriptionId(e.target.value)}
                      required
                    />
                  </div>
                </>
              )}

              {formError && (
                <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
                  {formError}
                </div>
              )}

              <Button type="submit" disabled={submitting}>
                {submitting ? 'Connecting...' : 'Connect'}
              </Button>
            </form>
          </CardContent>
        </Card>
      )}

      {error && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      )}

      {loading && <p className="text-muted-foreground">Loading providers...</p>}

      {!loading && providers.length === 0 && !error && (
        <p className="text-muted-foreground">No providers connected. Connect one to get started.</p>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {providers.map((provider) => (
          <Card key={`${provider.type}-${provider.name}`}>
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span className="truncate">{provider.name}</span>
                <div className="flex items-center gap-2">
                  <Badge variant="outline">{provider.type.toUpperCase()}</Badge>
                  <Badge variant={provider.ready ? 'default' : 'secondary'}>
                    {provider.ready ? 'Ready' : 'Not Ready'}
                  </Badge>
                </div>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-2 text-sm text-muted-foreground">
                {provider.conditions && provider.conditions.length > 0 && (
                  <div className="space-y-1">
                    {provider.conditions.map((cond, i) => (
                      <div key={i} className="flex items-center gap-2">
                        <span className="font-medium">{cond.type}:</span>
                        <span>{cond.status}</span>
                        {cond.reason && <span className="text-xs">({cond.reason})</span>}
                      </div>
                    ))}
                  </div>
                )}
                <div className="flex items-center justify-between pt-2">
                  <span>Created: {new Date(provider.createdAt).toLocaleDateString()}</span>
                  <Button
                    variant="destructive"
                    size="xs"
                    onClick={() => handleDelete(provider.name)}
                  >
                    Delete
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
