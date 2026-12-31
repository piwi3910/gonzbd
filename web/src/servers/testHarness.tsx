import { vi } from "vitest";
import { ServerDetail } from "./ServerDetail.tsx";
import { UsenetSettings } from "./UsenetSettings.tsx";

/**
 * What the old Usenet page showed, put together from the pieces of the Sources page: the pane of each
 * server, the settings of the whole protocol, and (with `adding`) the form of a new server.
 */
export function UsenetHarness({
  ids = ["s1", "s2"],
  adding = false,
}: {
  ids?: string[];
  adding?: boolean;
}) {
  const noop = () => undefined;
  return (
    <>
      {adding && (
        <ServerDetail id={null} onChanged={noop} onGone={noop} onOpen={noop} />
      )}
      {ids.map((id) => (
        <ServerDetail
          key={id}
          id={id}
          onChanged={noop}
          onGone={noop}
          onOpen={noop}
        />
      ))}
      <UsenetSettings push={vi.fn()} onChanged={noop} />
    </>
  );
}
