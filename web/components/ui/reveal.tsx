import { usePresence } from "@/lib/motion";

export const Appear = ({
  show,
  className,
  children
}: {
  show: boolean;
  className?: string;
  children: React.ReactNode;
}) => {
  const { ref, present } = usePresence<HTMLDivElement>(show, "rise");
  return present ? (
    <div ref={ref} className={className}>
      {children}
    </div>
  ) : null;
};
