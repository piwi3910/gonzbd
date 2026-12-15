// A stand-in for the parts of gonzbd's API the extension uses, with the key
// scopes of the real server: an add-only key adds and reads, an NZB-only key
// adds only. It records every call.

import { createServer, type IncomingMessage, type Server } from "node:http";
import type { AddressInfo } from "node:net";

export const ADD_KEY = "add-only-key";
export const NZB_KEY = "nzb-only-key";

export interface Call {
  method: string;
  path: string;
  key: string;
  url?: string;
  category?: string;
  links?: string[];
}

export interface Fake {
  server: Server;
  address: string;
  calls: Call[];
  close: () => Promise<void>;
}

async function readForm(req: IncomingMessage): Promise<FormData> {
  const r = new Request("http://x/", {
    method: "POST",
    headers: { "content-type": req.headers["content-type"] ?? "" },
    body: req as unknown as BodyInit,
    duplex: "half",
  } as RequestInit);
  return r.formData();
}

async function readJson(req: IncomingMessage): Promise<{ links?: string[] }> {
  const chunks: Buffer[] = [];
  for await (const c of req) chunks.push(c as Buffer);
  return JSON.parse(Buffer.concat(chunks).toString("utf8") || "{}");
}

export async function startFake(): Promise<Fake> {
  const calls: Call[] = [];
  const server = createServer((req, res) => {
    void (async () => {
      const path = (req.url ?? "").split("?")[0] ?? "";
      const key = String(req.headers["x-api-key"] ?? "");
      const call: Call = { method: req.method ?? "", path, key };
      calls.push(call);
      const send = (status: number, body: unknown) => {
        res.writeHead(status, { "content-type": "application/json" });
        res.end(JSON.stringify(body));
      };
      if (key !== ADD_KEY && key !== NZB_KEY)
        return send(401, { error: "unauthorized" });
      if (req.method === "GET" && path === "/api/v1/categories") {
        if (key === NZB_KEY)
          return send(403, { error: "this key may only add" });
        return send(200, {
          categories: [{ name: "*" }, { name: "tv" }, { name: "movies" }],
        });
      }
      if (req.method === "POST" && path === "/api/v1/jobs/check-duplicates") {
        await readForm(req);
        return send(200, { items: [] });
      }
      if (req.method === "POST" && path === "/api/v1/jobs") {
        const f = await readForm(req);
        call.url = String(f.get("url") ?? "");
        call.category = String(f.get("category") ?? "");
        return send(201, { ids: ["job1"] });
      }
      if (req.method === "POST" && path === "/api/v1/jobs/links") {
        const body = await readJson(req);
        call.links = body.links ?? [];
        const items = call.links.map((l, i) =>
          l.startsWith("magnet:")
            ? {
                line: i + 1,
                status: "unsupported",
                reason: "not supported yet",
              }
            : { line: i + 1, status: "added" },
        );
        return send(200, {
          items,
          added: items.filter((i) => i.status === "added").length,
          unsupported: items.filter((i) => i.status === "unsupported").length,
        });
      }
      return send(404, { error: "not found" });
    })();
  });
  await new Promise<void>((ok) => server.listen(0, "127.0.0.1", ok));
  const port = (server.address() as AddressInfo).port;
  return {
    server,
    address: `http://127.0.0.1:${port}`,
    calls,
    close: () => new Promise((ok) => server.close(() => ok())),
  };
}
