import { z } from "zod";

export const RequestBody = z.object({
  username: z.string(),
});
export const ResponseBody = z.object({
  exists: z.boolean(),
});

export type RequestBody = z.infer<typeof RequestBody>;
export type ResponseBody = z.infer<typeof ResponseBody>;
