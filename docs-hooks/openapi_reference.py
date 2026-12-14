"""MkDocs hook: renders api/openapi.yaml as static Markdown (GONZBD-214).

The page docs/api-reference.md holds the marker <!-- openapi-reference -->; this hook replaces it
with one section per path group and one entry per operation: scope, parameters, request fields and
responses. The result is plain HTML after the build, so it works on GitHub Pages with no script and
no network access at runtime, and it needs nothing beyond PyYAML, which MkDocs already depends on.
"""

import os
import re

import yaml

MARKER = "<!-- openapi-reference -->"
METHODS = ("get", "put", "post", "patch", "delete")
SPEC = os.path.join(os.path.dirname(__file__), "..", "api", "openapi.yaml")

SCOPE_TEXT = {
    "read": "read token or key",
    "write": "write token",
    "admin": "admin token",
    "session": "signed-in browser session only",
    "none": "no credential (signs in)",
}


def _cell(text):
    text = " ".join(str(text or "").split())
    return text.replace("|", "\\|")


def _resolve(spec, node):
    seen = 0
    while isinstance(node, dict) and "$ref" in node and seen < 10:
        cur = spec
        for part in node["$ref"].lstrip("#/").split("/"):
            cur = cur[part]
        node = cur
        seen += 1
    return node


def _type(spec, schema):
    schema = _resolve(spec, schema) or {}
    if "enum" in schema:
        return "one of " + ", ".join("`%s`" % v for v in schema["enum"])
    t = schema.get("type", "object" if "properties" in schema else "")
    if t == "array":
        return "array of " + (_type(spec, schema.get("items", {})) or "values")
    if "allOf" in schema:
        return "object"
    return t or "value"


def _fields(spec, schema):
    schema = _resolve(spec, schema) or {}
    props, required = {}, set(schema.get("required", []))
    for part in schema.get("allOf", []):
        part = _resolve(spec, part)
        props.update(part.get("properties", {}))
        required |= set(part.get("required", []))
    props.update(schema.get("properties", {}))
    rows = []
    for name, sub in props.items():
        sub_r = _resolve(spec, sub) or {}
        desc = (sub or {}).get("description") or sub_r.get("description", "")
        rows.append(
            "| `%s`%s | %s | %s |"
            % (
                name,
                " (required)" if name in required else "",
                _type(spec, sub),
                _cell(desc),
            )
        )
    return rows


def _operation(spec, path, item, method):
    op = item[method]
    out = ["### `%s %s`" % (method.upper(), path), ""]
    if op.get("deprecated"):
        since = op.get("x-deprecated-since", "")
        succ = op.get("x-successor", "")
        out += [
            '!!! warning "Deprecated"',
            "    Marked deprecated on %s%s. Responses carry a `Deprecation` header."
            % (since, "; use `%s` instead" % succ if succ else ""),
            "",
        ]
    if op.get("summary"):
        out += ["**%s**" % op["summary"].rstrip("."), ""]
    out += [
        "Needs: %s."
        % SCOPE_TEXT.get(op.get("x-required-scope", ""), "see Authentication"),
        "",
    ]
    if op.get("description"):
        out += [" ".join(str(op["description"]).split()), ""]
    params = [
        _resolve(spec, p) for p in item.get("parameters", []) + op.get("parameters", [])
    ]
    if params:
        out += ["| Parameter | In | Type | Description |", "| --- | --- | --- | --- |"]
        for p in params:
            out.append(
                "| `%s`%s | %s | %s | %s |"
                % (
                    p.get("name"),
                    " (required)" if p.get("required") else "",
                    p.get("in"),
                    _type(spec, p.get("schema", {})),
                    _cell(p.get("description")),
                )
            )
        out.append("")
    body = _resolve(spec, op.get("requestBody", {})) or {}
    for ctype, media in (body.get("content") or {}).items():
        rows = _fields(spec, media.get("schema", {}))
        out.append(
            "Request body (`%s`)%s:"
            % (ctype, "" if rows else " is a free-form document")
        )
        out.append("")
        if rows:
            out += (
                ["| Field | Type | Description |", "| --- | --- | --- |"] + rows + [""]
            )
    resp = []
    for code, r in (op.get("responses") or {}).items():
        r = _resolve(spec, r) or {}
        resp.append("| `%s` | %s |" % (code, _cell(r.get("description"))))
    if resp:
        out += ["| Status | Meaning |", "| --- | --- |"] + resp + [""]
    return out


def render(spec_path=SPEC):
    with open(spec_path, encoding="utf-8") as f:
        spec = yaml.safe_load(f)
    groups = {}
    for path, item in spec["paths"].items():
        parts = path.split("/")
        groups.setdefault(parts[3] if len(parts) > 3 else "other", []).append(
            (path, item)
        )
    out = []
    for name in sorted(groups):
        out += ["## %s" % name.replace("-", " ").capitalize(), ""]
        for path, item in sorted(groups[name]):
            for m in METHODS:
                if m in item:
                    out += _operation(spec, path, item, m)
    return "\n".join(out)


def on_page_markdown(markdown, page, config, files):
    if MARKER not in markdown:
        return markdown
    return re.sub(re.escape(MARKER), lambda _: render(), markdown)
