import { Toast } from "@/-ui/toast";

export function ToastList() {
  const { toasts } = Toast.useToastManager();

  return toasts.map((toast) => (
    <Toast
      key={toast.id}
      toast={toast}
      variant={toast.type as Toast.Variants["variant"]}
    >
      <Toast.Content className="flex gap-2">
        <Toast.Icon />
        <div className="flex flex-col">
          <Toast.Title />
          <Toast.Description />
        </div>
        <Toast.Close aria-label="Close" />
      </Toast.Content>
    </Toast>
  ));
}
