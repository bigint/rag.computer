import { AuthCard } from "@/components/auth/auth-page";
import { Icon } from "@/components/icon";
import { ButtonLink } from "@/components/ui/button";

export const DoneStep = () => {
  return (
    <AuthCard label="Next steps">
      <p className="flex items-center gap-2 text-sm">
        <Icon name="check" className="text-ok" />
        Your admin account is signed in.
      </p>
      <div className="flex flex-col gap-2">
        <ButtonLink href="/collections?new=1" variant="primary" block>
          <Icon name="plus" />
          Create a collection
        </ButtonLink>
        <ButtonLink href="/" block>
          Open the overview
        </ButtonLink>
      </div>
    </AuthCard>
  );
};
