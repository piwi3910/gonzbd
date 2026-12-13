import { CategoriesCard } from "./CategoriesCard.tsx";
import type { Push } from "./common.tsx";
import { PostProcessSection } from "./PostProcessSection.tsx";
import { StorageSection } from "./StorageSection.tsx";

/** Storage and categories: the category list and editor, the folders and the health check. */
export function StoragePane({ push }: { push: Push }) {
  return (
    <>
      <CategoriesCard push={push} />
      <StorageSection push={push} />
      <PostProcessSection push={push} only="health" />
    </>
  );
}
