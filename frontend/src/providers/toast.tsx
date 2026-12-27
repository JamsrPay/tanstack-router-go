import { toastManager } from "@/lib/toast";
import type { PropsWithChildren } from "react";
import { Toast } from "@/-ui/toast";
import { ToastList } from "./toast-list";

export interface ToastProviderProps extends PropsWithChildren {}

export function ToastProvider({ children }: ToastProviderProps) {
  return (
    <Toast.Provider
      toastManager={toastManager}
      timeout={3000}
    >
      {children}
      <Toast.Portal>
        <Toast.Viewport>
          <ToastList />
        </Toast.Viewport>
      </Toast.Portal>
    </Toast.Provider>
  );
}
