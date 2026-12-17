import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { LineChart, Sparkline } from "./index.ts";

afterEach(cleanup);

// A null is the time the app was not running (the series has a gap there):
// the line must break, not run to zero or join the two sides.
describe("chart gaps", () => {
  it("breaks the line chart at a null into separate runs", () => {
    const { container } = render(
      <LineChart series={[{ data: [5, 6, null, null, 7, 8, null, 9] }]} />,
    );
    const lines = [...container.querySelectorAll("polyline")];
    expect(
      lines.map((l) => l.getAttribute("points")!.split(" ").length),
    ).toEqual([2, 2, 2]);
    expect(container.querySelectorAll("polygon").length).toBe(3);
    // No point sits on the zero line because of a gap.
    for (const l of lines)
      for (const p of l.getAttribute("points")!.split(" "))
        expect(Number(p.split(",")[1])).toBeLessThan(160);
  });

  it("breaks the sparkline at a null", () => {
    const { container } = render(<Sparkline data={[1, 2, null, 3, 4, 5]} />);
    expect(container.querySelectorAll("polyline").length).toBe(2);
  });

  it("draws nothing for a series that is all gap", () => {
    const { container } = render(<Sparkline data={[null, null, null]} />);
    expect(container.querySelectorAll("polyline").length).toBe(0);
  });
});
