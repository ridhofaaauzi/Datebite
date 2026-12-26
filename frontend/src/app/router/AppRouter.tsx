import { lazy, Suspense, type ReactNode } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { FoodLoader } from "@/components/feedback/FoodLoader";
import { AppLayout } from "@/components/layout/AppLayout";
import { useAuth } from "@/features/auth/AuthContext";

const LandingPage = lazy(() => import("@/features/landing/LandingPage"));
const AuthPage = lazy(() => import("@/features/auth/AuthPage"));
const ResetPasswordPage = lazy(
  () => import("@/features/auth/ResetPasswordPage")
);
const DashboardPage = lazy(() => import("@/features/dashboard/DashboardPage"));
const PartnerRoomPage = lazy(() => import("@/features/partner/PartnerRoomPage"));
const PreferencesPage = lazy(
  () => import("@/features/preferences/PreferencesPage")
);
const FoodMatchingPage = lazy(
  () => import("@/features/matching/FoodMatchingPage")
);
const TerserahModePage = lazy(
  () => import("@/features/matching/TerserahModePage")
);
const RestaurantFinderPage = lazy(
  () => import("@/features/restaurants/RestaurantFinderPage")
);
const WishlistPage = lazy(() => import("@/features/wishlist/WishlistPage"));
const HistoryPage = lazy(() => import("@/features/history/HistoryPage"));
const ProfilePage = lazy(() => import("@/features/profile/ProfilePage"));
const AiRecommendPage = lazy(
  () => import("@/features/matching/AiRecommendPage")
);
const SplitBillPage = lazy(
  () => import("@/features/split-bill/SplitBillPage")
);

function PageLoader() {
  return <FoodLoader fullScreen message="Menyiapkan meja berdua..." />;
}

function ProtectedRoute({ children }: { children: ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth();
  const location = useLocation();

  if (isLoading) {
    return <PageLoader />;
  }

  if (!isAuthenticated) {
    return (
      <Navigate to="/auth" replace state={{ from: location.pathname }} />
    );
  }

  return <>{children}</>;
}

export function AppRouter() {
  return (
    <Suspense fallback={<PageLoader />}>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/auth" element={<AuthPage />} />
        <Route path="/reset-password" element={<ResetPasswordPage />} />

        <Route
          element={
            <ProtectedRoute>
              <AppLayout />
            </ProtectedRoute>
          }
        >
          <Route path="/dashboard" element={<DashboardPage />} />
          <Route path="/partner" element={<PartnerRoomPage />} />
          <Route path="/preferences" element={<PreferencesPage />} />
          <Route path="/matching" element={<FoodMatchingPage />} />
          <Route path="/terserah" element={<TerserahModePage />} />
          <Route path="/restaurants" element={<RestaurantFinderPage />} />
          <Route path="/wishlist" element={<WishlistPage />} />
          <Route path="/history" element={<HistoryPage />} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route path="/ai" element={<AiRecommendPage />} />
          <Route path="/split-bill" element={<SplitBillPage />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Suspense>
  );
}
