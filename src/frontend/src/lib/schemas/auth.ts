import { z } from "zod";
export const loginSchema = z.object({
  identifier: z
    .string()
    .trim()
    .min(1, "Enter your student or staff ID.")
    .max(30, "Use at most 30 characters."),
  password: z.string().min(1, "Enter your password.").max(1024),
});
export type LoginInput = z.infer<typeof loginSchema>;
