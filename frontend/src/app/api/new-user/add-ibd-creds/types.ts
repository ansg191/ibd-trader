import { z } from "zod";

export const RequestBody = z.object({
  username: z.string(),
  password: z.string(),
});
export const ResponseBody = z.object({});

export type RequestBody = z.infer<typeof RequestBody>;
export type ResponseBody = z.infer<typeof ResponseBody>;
