/** The toast after the Add NZB dialog submitted: how many were added, and how many NZBs inside archives were refused as duplicates. */
export function addedToast(
  count: number,
  paused: boolean,
  refused = 0,
): string {
  const noun = (n: number) => (n === 1 ? "NZB" : "NZBs");
  let msg = `Added ${count} ${noun(count)} to the queue${paused ? ", paused" : ""}`;
  if (refused > 0) {
    msg += `; ${refused} ${noun(refused)} inside archives refused as ${refused === 1 ? "a duplicate" : "duplicates"}`;
  }
  return msg + ".";
}
