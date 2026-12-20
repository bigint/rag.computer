import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

type DocLinkProps = {
  page: string;
  className?: string;
  children: ReactNode;
};

export const DocLink = ({ page, className, children }: DocLinkProps) => (
  <Link to="/docs/$" params={{ _splat: page }} className={className}>
    {children}
  </Link>
);
