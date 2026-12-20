import { ConfirmButton } from "@/components/confirm-button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { useAction } from "@/lib/api/action";
import { startOver } from "@/lib/api/query-client";
import { signOutEverywhere } from "../changes";

export const SessionsCard = () => {
  const out = useAction({
    run: signOutEverywhere,
    done: () => {
      startOver("/sign-in");
      return { notice: "Signed out everywhere." };
    },
    alert: true
  });
  return (
    <Card as="section" aria-labelledby="h-sessions" className="min-w-0">
      <CardHeader id="h-sessions" title="Sessions" />
      <CardBody>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="min-w-60 flex-1">
            <div className="font-medium">Sign out everywhere</div>
            <div className="text-xs text-ink-muted">
              Ends every session of yours, on this browser and all others. API
              keys keep working.
            </div>
          </div>
          <ConfirmButton
            message="Sign out everywhere?"
            detail="Every browser signed in as you, this one too, has to sign in again."
            disabled={out.isPending}
            onConfirm={() => out.mutate()}
          >
            Sign out everywhere
          </ConfirmButton>
        </div>
      </CardBody>
    </Card>
  );
};
