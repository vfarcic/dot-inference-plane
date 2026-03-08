import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import LoginPage from '@/pages/LoginPage';
import CatalogPage from '@/pages/CatalogPage';
import CatalogDetailPage from '@/pages/CatalogDetailPage';
import ProvidersPage from '@/pages/ProvidersPage';
import ClustersPage from '@/pages/ClustersPage';
import ClusterCreatePage from '@/pages/ClusterCreatePage';
import ClusterDetailPage from '@/pages/ClusterDetailPage';
import ModelsPage from '@/pages/ModelsPage';
import ModelDeployPage from '@/pages/ModelDeployPage';
import ModelDetailPage from '@/pages/ModelDetailPage';
import AppLayout from '@/components/layout/AppLayout';

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const token = sessionStorage.getItem('token');
  if (!token) return <Navigate to="/login" replace />;
  return <>{children}</>;
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          element={
            <ProtectedRoute>
              <AppLayout />
            </ProtectedRoute>
          }
        >
          <Route path="/catalog" element={<CatalogPage />} />
          <Route path="/catalog/*" element={<CatalogDetailPage />} />
          <Route path="/providers" element={<ProvidersPage />} />
          <Route path="/clusters" element={<ClustersPage />} />
          <Route path="/clusters/new" element={<ClusterCreatePage />} />
          <Route path="/clusters/:namespace/:name" element={<ClusterDetailPage />} />
          <Route path="/models" element={<ModelsPage />} />
          <Route path="/models/deploy/*" element={<ModelDeployPage />} />
          <Route path="/models/:namespace/:name" element={<ModelDetailPage />} />
        </Route>
        <Route path="*" element={<Navigate to="/catalog" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
