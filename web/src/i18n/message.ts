// A small ICU-style message formatter: {name} interpolation, {n, plural, one
// {# file} other {# files}} and {x, select, a {..} other {..}}. It is the
// subset the catalogues use; see docs/translations.md. No dependency, about
// one kilobyte gzipped (GONZBD-192).

export type Param = string | number;
export type Params = Record<string, Param>;

export type Node =
  | string
  | { kind: "arg"; name: string }
  | {
      kind: "plural" | "select";
      name: string;
      cases: Record<string, Node[]>;
    };

const cache = new Map<string, Node[]>();

export function parse(src: string): Node[] {
  const hit = cache.get(src);
  if (hit) return hit;
  let i = 0;
  const space = (c: string | undefined) => c !== undefined && /\s/.test(c);
  const seq = (stop: boolean): Node[] => {
    const out: Node[] = [];
    let text = "";
    const flush = () => {
      if (text) out.push(text);
      text = "";
    };
    while (i < src.length) {
      const c = src[i]!;
      if (c === "}" && stop) break;
      if (c !== "{") {
        text += c;
        i++;
        continue;
      }
      flush();
      i++;
      let name = "";
      while (i < src.length && src[i] !== "," && src[i] !== "}")
        name += src[i++];
      name = name.trim();
      if (src[i] === "}") {
        i++;
        out.push({ kind: "arg", name });
        continue;
      }
      i++; // the comma
      let kind = "";
      while (i < src.length && src[i] !== ",") kind += src[i++];
      i++;
      kind = kind.trim();
      if (kind !== "plural" && kind !== "select") {
        throw new Error(`message "${src}": unknown argument type "${kind}"`);
      }
      const cases: Record<string, Node[]> = {};
      for (;;) {
        while (space(src[i])) i++;
        if (i >= src.length)
          throw new Error(`message "${src}": unclosed ${kind}`);
        if (src[i] === "}") {
          i++;
          break;
        }
        let label = "";
        while (i < src.length && src[i] !== "{" && !space(src[i]))
          label += src[i++];
        while (space(src[i])) i++;
        if (src[i] !== "{") {
          throw new Error(`message "${src}": case "${label}" has no body`);
        }
        i++;
        cases[label] = seq(true);
        i++; // the closing brace of the case
      }
      out.push({ kind, name, cases });
    }
    flush();
    return out;
  };
  const nodes = seq(false);
  cache.set(src, nodes);
  return nodes;
}

/** The names of the arguments a message takes; the tests compare them across languages. */
export function paramNames(src: string): string[] {
  const names = new Set<string>();
  const walk = (ns: Node[]) => {
    for (const n of ns) {
      if (typeof n === "string") continue;
      names.add(n.name);
      if (n.kind !== "arg") Object.values(n.cases).forEach(walk);
    }
  };
  walk(parse(src));
  return [...names].sort();
}

/** Formats `src` for `locale` with `params`. */
export function formatMessage(
  src: string,
  locale: string,
  params: Params = {},
): string {
  const nf = new Intl.NumberFormat(locale);
  const show = (v: Param | undefined): string =>
    v === undefined ? "" : typeof v === "number" ? nf.format(v) : v;
  const run = (ns: Node[], count?: number): string =>
    ns
      .map((n) => {
        if (typeof n === "string") {
          return count === undefined ? n : n.replaceAll("#", nf.format(count));
        }
        if (n.kind === "arg") return show(params[n.name]);
        const v = params[n.name];
        if (n.kind === "select") {
          return run(n.cases[String(v)] ?? n.cases.other ?? []);
        }
        const num = Number(v);
        const exact = n.cases[`=${num}`];
        if (exact) return run(exact, num);
        const cat = new Intl.PluralRules(locale).select(num);
        return run(n.cases[cat] ?? n.cases.other ?? [], num);
      })
      .join("");
  return run(parse(src));
}
