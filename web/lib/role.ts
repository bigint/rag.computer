import { useQuery } from "@tanstack/react-query";
import { queries } from "@/lib/api/queries";
import type { Role } from "@/lib/api/types";

export const roles: Role[] = ["member", "admin"];

export const useRole = (): Role => {
  const { data } = useQuery(queries.me());
  return data?.user.role ?? "member";
};

export const can = (role: Role, need: Role): boolean => {
  return roles.indexOf(role) >= roles.indexOf(need);
};

export const roleNames: Record<Role, string> = {
  member: "Member",
  admin: "Admin"
};

export const useCan = (need: Role): boolean => {
  return can(useRole(), need);
};
