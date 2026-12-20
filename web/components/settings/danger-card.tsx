import { ConfirmButton } from "@/components/confirm-button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";

export const DangerCard = ({
  id,
  title,
  what,
  detail,
  confirm,
  confirmDetail,
  typeToConfirm,
  button,
  pending,
  onConfirm,
  children
}: {
  id: string;
  title: string;
  what: string;
  detail: React.ReactNode;
  confirm: string;
  confirmDetail: React.ReactNode;
  typeToConfirm?: string;
  button: string;
  pending: boolean;
  onConfirm: () => void;
  children?: React.ReactNode;
}) => {
  return (
    <Card
      as="section"
      id={id}
      aria-labelledby={`h-${id}`}
      className="min-w-0"
      danger
    >
      <CardHeader id={`h-${id}`} title={title} />
      <CardBody>
        {children}
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="min-w-60 flex-1">
            <div className="font-medium">{what}</div>
            <div className="text-xs text-ink-muted">{detail}</div>
          </div>
          <ConfirmButton
            message={confirm}
            detail={confirmDetail}
            typeToConfirm={typeToConfirm}
            variant="danger"
            disabled={pending}
            onConfirm={onConfirm}
          >
            {button}
          </ConfirmButton>
        </div>
      </CardBody>
    </Card>
  );
};
