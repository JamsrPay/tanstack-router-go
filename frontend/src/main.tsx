import { RouterProvider, createRouter } from "@tanstack/react-router";
import { StrictMode } from "react";
import ReactDOM from "react-dom/client";
import {
  MutationCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
import { toastManager } from "./lib/toast.ts";
import { AppProvider } from "./providers/index.tsx";
import { cryptoAssetsQueryOptions } from "./routes/-hooks/use-currency-options.ts";
import { routeTree } from "./routeTree.gen.ts";
import "./styles.css";

const queryClient = new QueryClient({
  mutationCache: new MutationCache({
    onError(error) {
      toastManager.add({
        title:
          error instanceof Error ? error.message : "Something went wrong",
        type: "error",
      });
    },
  }),
  defaultOptions: {
    mutations: { retry: false },
    queries: { retry: 1 },
  },
});

void queryClient.prefetchQuery(cryptoAssetsQueryOptions).catch(() => {});

const router = createRouter({
  routeTree,
  context: { queryClient },
  defaultPreload: "intent",
  scrollRestoration: true,
  defaultStructuralSharing: true,
  defaultPreloadStaleTime: 0,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

const rootElement = document.getElementById("app");
if (rootElement && !rootElement.innerHTML) {
  const root = ReactDOM.createRoot(rootElement);
  root.render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <AppProvider>
          <RouterProvider router={router} />
        </AppProvider>
      </QueryClientProvider>
    </StrictMode>,
  );
}
