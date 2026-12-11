import { api } from "../api/client.ts";
import type { Category, SubmitResult } from "../api/types.ts";

/** What the user chose on the Add view; an empty string means "not set, let the server decide". */
export interface AddOptions {
  category: string;
  priority: string;
  password: string;
  postProcess: string;
}

export const emptyOptions: AddOptions = {
  category: "",
  priority: "",
  password: "",
  postProcess: "",
};

/** Post-processing levels, SABnzbd's numbering (categories use the same). */
export const POST_PROCESS = [
  { value: "0", label: "None" },
  { value: "1", label: "Repair" },
  { value: "2", label: "Repair and unpack" },
  { value: "3", label: "Repair, unpack and delete archives" },
];

// The API answers {categories: [...]}.
export const fetchCategories = () =>
  api<{ categories: Category[] }>("/api/v1/categories").then(
    (r) => r.categories ?? [],
  );

/**
 * Submits one NZB as its own request, so each file gets its own outcome: a bad
 * file cannot take the rest of the batch down with it.
 */
export function submitNzb(file: File, o: AddOptions, allowDuplicate: boolean) {
  const form = new FormData();
  form.append("nzb", file, file.name);
  if (o.category) form.append("category", o.category);
  if (o.priority) form.append("priority", o.priority);
  if (o.password) form.append("password", o.password);
  if (o.postProcess) form.append("post_process", o.postProcess);
  if (allowDuplicate) form.append("allow_duplicate", "true");
  return api<SubmitResult>("/api/v1/jobs", { method: "POST", body: form });
}
