import { describe, expect, it } from "vitest";
import { qrMatrix, QR_MAX_BYTES } from "./qr.ts";

const rows = (m: boolean[][]) =>
  m.map((r) => r.map((v) => (v ? "#" : ".")).join(""));

// Reference matrices from `qrencode -l L -8 -m 0 -t ASCII`.
const HELLO = [
  "#######..#.##.#######",
  "#.....#.##.#..#.....#",
  "#.###.#.##..#.#.###.#",
  "#.###.#..#.#..#.###.#",
  "#.###.#.#...#.#.###.#",
  "#.....#.#..##.#.....#",
  "#######.#.#.#.#######",
  "........#####........",
  "##.#..##.##...###.##.",
  ".#####.###....#....##",
  "..##.####.#.##...##.#",
  "...#.#..#..#.....#.##",
  "....#.##.##.#.#.#....",
  "........####...##.#.#",
  "#######.###..#.#.###.",
  "#.....#..#####.##....",
  "#.###.#..#.#..###...#",
  "#.###.#.#.##...#.####",
  "#.###.#..##.#...#.#.#",
  "#.....#.###..##......",
  "#######.#.###..#.#.#.",
];

const URL = [
  "#######..#..#..##.#######",
  "#.....#.#..###.##.#.....#",
  "#.###.#.#####..#..#.###.#",
  "#.###.#..###......#.###.#",
  "#.###.#.#....#.#..#.###.#",
  "#.....#.##.#.####.#.....#",
  "#######.#.#.#.#.#.#######",
  "........##..#..##........",
  "##.#..##..#..#....###.##.",
  "#####..#..##..#...##....#",
  "###.####.##...#...#.#..##",
  "###....##....##.#.##.....",
  ".#...###....#####.##.#.##",
  "...#.#...######.###..##.#",
  "#..#..###...#...#..#..#.#",
  ".#.###.##.#.##.#.###.#.#.",
  "##...##..#.##.#########..",
  "........#.#..#..#...###.#",
  "#######.###...###.#.#..##",
  "#.....#.....#..##...###..",
  "#.###.#...#.##..#####..#.",
  "#.###.#.##....####..#.#..",
  "#.###.#...#.####.#.####.#",
  "#.....#.#....##.#....#...",
  "#######.##...##.####...##",
];

describe("QR encoder", () => {
  it("makes the matrix qrencode makes for a version 1 code", () => {
    expect(rows(qrMatrix("hello"))).toEqual(HELLO);
  });

  it("makes the same modules as qrencode for a version 2 code (mask chosen by qrencode)", () => {
    expect(rows(qrMatrix("http://192.168.1.20:8080/", 7))).toEqual(URL);
  });

  it("makes the same modules as qrencode for a version 10 code with four blocks", async () => {
    const text = "https://example.com/" + "b".repeat(150);
    const digest = await crypto.subtle.digest(
      "SHA-256",
      new TextEncoder().encode(rows(qrMatrix(text)).join("|") + "|"),
    );
    const sha = [...new Uint8Array(digest)]
      .map((b) => b.toString(16).padStart(2, "0"))
      .join("");
    expect(sha).toBe(
      "0f9a664d36e673941b7edfb127b79a385ce3febd109f14e9304d9ec8a8d7b8e2",
    );
  });

  it("is square, has finder patterns and grows with the text", () => {
    const small = qrMatrix("a");
    const big = qrMatrix("a".repeat(100));
    expect(small.length).toBe(21);
    expect(small.every((r) => r.length === 21)).toBe(true);
    expect(big.length).toBeGreaterThan(small.length);
    // dark corners of the top left finder pattern
    expect(small[0]![0]).toBe(true);
    expect(small[6]![6]).toBe(true);
    expect(small[1]![1]).toBe(false);
  });

  it("refuses text that does not fit", () => {
    expect(() => qrMatrix("a".repeat(QR_MAX_BYTES))).not.toThrow();
    expect(() => qrMatrix("a".repeat(QR_MAX_BYTES + 1))).toThrow(/too long/);
  });
});
