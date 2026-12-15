import { describe, expect, it } from "vitest";
import { classifyDownload, classifyLink, linksInText } from "./classify.ts";

describe("classifyLink", () => {
  it.each([
    ["https://indexer.example/get/abc.nzb", "nzb"],
    ["https://indexer.example/get/ABC.NZB?apikey=1", "nzb"],
    ["https://indexer.example/get/a%20b.nzb", "nzb"],
    ["https://indexer.example/dl/x.torrent", "torrent"],
    ["https://indexer.example/api?t=get&id=1", "http"],
    ["http://10.0.0.2/nzb/1", "http"],
    ["magnet:?xt=urn:btih:abc", "magnet"],
    ["MAGNET:?xt=urn:btih:abc", "magnet"],
    ["  https://x.example/a.nzb  ", "nzb"],
  ])("%s is %s", (link, kind) => {
    expect(classifyLink(link).kind).toBe(kind);
  });

  it.each([
    "javascript:alert(1)",
    "mailto:a@b.example",
    "file:///etc/passwd",
    "data:text/plain,hi",
    "blob:https://x.example/uuid",
    "ftp://x.example/a.nzb",
    "magnet:xt=nothing",
    "not a url",
    "",
  ])("%s is never sent", (link) => {
    expect(classifyLink(link).kind).toBe("unsupported");
  });

  it("trims the link it returns", () => {
    expect(classifyLink("  https://x.example/a.nzb \n").url).toBe(
      "https://x.example/a.nzb",
    );
  });
});

describe("classifyDownload", () => {
  it("finds an NZB by its file name, MIME type or address", () => {
    expect(
      classifyDownload({
        url: "https://x.example/get?id=1",
        filename: "/tmp/My.Show.nzb",
      }),
    ).toBe("nzb");
    expect(
      classifyDownload({
        url: "https://x.example/get?id=1",
        mime: "application/x-nzb; charset=x",
      }),
    ).toBe("nzb");
    expect(classifyDownload({ url: "https://x.example/a.nzb" })).toBe("nzb");
    expect(
      classifyDownload({
        url: "https://x.example/get",
        finalUrl: "https://cdn.example/a.nzb",
      }),
    ).toBe("nzb");
  });

  it("finds a torrent", () => {
    expect(
      classifyDownload({
        url: "https://x.example/t",
        filename: "C:\\dl\\a.torrent",
      }),
    ).toBe("torrent");
    expect(
      classifyDownload({
        url: "https://x.example/t",
        mime: "application/x-bittorrent",
      }),
    ).toBe("torrent");
  });

  it("leaves everything else with the browser", () => {
    expect(
      classifyDownload({ url: "https://x.example/a.zip", filename: "a.zip" }),
    ).toBeNull();
    expect(
      classifyDownload({
        url: "https://x.example/a.nzb.exe",
        filename: "a.nzb.exe",
      }),
    ).toBeNull();
    // gonzbd cannot fetch these addresses.
    expect(
      classifyDownload({
        url: "blob:https://x.example/uuid",
        filename: "a.nzb",
      }),
    ).toBeNull();
    expect(
      classifyDownload({
        url: "data:application/x-nzb;base64,AA==",
        mime: "application/x-nzb",
      }),
    ).toBeNull();
    expect(classifyDownload({ url: "file:///a.nzb" })).toBeNull();
    expect(classifyDownload({})).toBeNull();
  });
});

describe("linksInText", () => {
  it("picks http, https and magnet links, once each, in order", () => {
    const text = [
      "See https://a.example/1.nzb, and (https://b.example/x?y=1).",
      "again https://a.example/1.nzb",
      "magnet:?xt=urn:btih:abc&dn=x",
      "mailto:me@example.org ftp://c.example/z",
    ].join("\n");
    expect(linksInText(text)).toEqual([
      "https://a.example/1.nzb",
      "https://b.example/x?y=1",
      "magnet:?xt=urn:btih:abc&dn=x",
    ]);
  });

  it("finds nothing in plain text", () => {
    expect(linksInText("no links here")).toEqual([]);
  });
});
