import { del, patch, post } from "@/lib/api/client";
import type { CreateUserInput, UpdateUserInput, User } from "@/lib/api/types";

export const createUser = (input: CreateUserInput): Promise<User> => {
  return post<User>("/v1/admin/users", input);
};

export const updateUser = (
  id: string,
  input: UpdateUserInput
): Promise<User> => {
  return patch<User>(`/v1/admin/users/${id}`, input);
};

export const deleteUser = (id: string): Promise<void> => {
  return del(`/v1/admin/users/${id}`);
};
