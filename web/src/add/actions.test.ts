import { describe, expect, it } from "vitest";
import {
  detectKind,
  protocolOf,
  takesPassword,
  type Source,
} from "./actions.ts";

const file = (name: string): Source => ({
  kind: "file",
  file: new File(["x"], name),
});
const url = (u: string): Source => ({ kind: "url", url: u });

// GONZBD-283: every row of mixed input is recognised with the protocol that fetches it.
describe("protocolOf", () => {
  const protocol = (s: Source) => protocolOf(detectKind(s));

  it("tells an NZB, a torrent file, a magnet link, a web link and an sftp path apart", () => {
    expect(protocol(file("Show.S01E01.nzb"))).toBe("nzb");
    expect(protocol(file("Show.nzb.gz"))).toBe("nzb");
    expect(protocol(file("Movie.torrent"))).toBe("torrent");
    expect(protocol(url("magnet:?xt=urn:btih:abc"))).toBe("torrent");
    expect(protocol(url("https://t.example/a.torrent"))).toBe("torrent");
    expect(protocol(url("https://x.example/disc.iso"))).toBe("http");
    expect(protocol(file("Disc.meta4"))).toBe("http");
    expect(protocol(url("https://x.example/get.metalink"))).toBe("http");
    expect(protocol(url("sftp://nas.example/share/a.rar"))).toBe("remote");
    expect(protocol(url("ftps://nas.example/a.bin"))).toBe("remote");
    expect(protocol(url("webdavs://nas.example/a.bin"))).toBe("remote");
    expect(protocol(url("s3://bucket/key"))).toBe("remote");
    expect(
      protocol({ kind: "remote", sourceId: "r1", path: "a", label: "a" }),
    ).toBe("remote");
    expect(protocol(url("https://indexer.example/getnzb/abc"))).toBe("nzb");
  });

  it("is debrid for a row sent to a debrid account, whatever it was recognised as", () => {
    const magnet = detectKind(url("magnet:?xt=urn:btih:abc"));
    expect(protocolOf(magnet, true)).toBe("debrid");
    expect(protocolOf(magnet, false)).toBe("torrent");
  });
});

describe("takesPassword", () => {
  it("is true for an NZB and for an archive, false for a torrent, a plain web file and debrid", () => {
    const nzb = detectKind(file("a.nzb"));
    expect(takesPassword(nzb, "a.nzb")).toBe(true);
    expect(takesPassword(nzb, "a.nzb", true)).toBe(false);
    const archive = detectKind(url("https://x.example/a.zip"));
    expect(takesPassword(archive, "x.example/a.zip")).toBe(true);
    expect(
      takesPassword(detectKind(url("https://x.example/a.iso")), "a.iso"),
    ).toBe(false);
    expect(
      takesPassword(detectKind(url("magnet:?xt=urn:btih:a")), "magnet:a"),
    ).toBe(false);
    expect(takesPassword(detectKind(file("a.torrent")), "a.torrent")).toBe(
      false,
    );
    expect(takesPassword(detectKind(url("sftp://h/a.rar")), "h/a.rar")).toBe(
      true,
    );
  });
});
