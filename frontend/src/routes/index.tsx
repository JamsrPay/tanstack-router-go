import { createFileRoute } from "@tanstack/react-router";
import { Card } from "@/-ui/card";
import { CreatePaymentForm } from "./-components/create-payment-form";

export const Route = createFileRoute("/")({
  component: PaymentIndexPage,
});

function PaymentIndexPage() {
  return (
    <div className="flex min-h-svh items-center justify-center px-4 py-6">
      <Card className="w-full max-w-md">
        <Card.Header>
          <Card.Title>Create Payment</Card.Title>
        </Card.Header>
        <Card.Content>
          <CreatePaymentForm />
        </Card.Content>
      </Card>
    </div>
  );
}
