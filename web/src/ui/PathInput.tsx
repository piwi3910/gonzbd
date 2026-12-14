import { useRef, useState } from "react";
import { IconButton, Input, type InputProps } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { FolderPicker, relativeTo } from "./FolderPicker.tsx";
import "./pathpicker.css";

export interface PathInputProps extends InputProps {
  /**
   * For a field that holds a path relative to a folder (a category's output
   * folder is relative to the complete folder): the browser starts there and
   * a folder inside it is entered as the relative path.
   */
  base?: string;
}

/** Puts a value into a controlled input the way typing does, so the field's own onChange runs. */
function fill(input: HTMLInputElement, value: string) {
  const set = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    "value",
  )?.set;
  set?.call(input, value);
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

/**
 * A text field for a path on the server with a Browse button that opens the
 * folder browser. Picking a folder fills the field as if it was typed, so the
 * field's onChange and any validation on it run unchanged.
 */
export function PathInput({ base, ...props }: PathInputProps) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const locked = !!props.disabled || !!props.readOnly;
  const name =
    props["aria-label"] ??
    (typeof props.label === "string" ? props.label : t("ui.pathInput.path"));
  const pick = (abs: string) => {
    setOpen(false);
    const input = root.current?.querySelector("input");
    if (input) {
      fill(input, base ? relativeTo(base, abs) : abs);
      input.focus();
    }
  };
  const current = String(props.value ?? "").trim();
  return (
    <div ref={root} className="gz-pathin">
      <Input
        {...props}
        trailing={
          <IconButton
            icon="folder-open"
            label={t("ui.pathInput.browse", { name })}
            className="gz-pathin__btn"
            disabled={locked}
            onClick={() => setOpen(true)}
          />
        }
      />
      {open && (
        <FolderPicker
          value={current}
          base={base}
          onPick={pick}
          onClose={() => setOpen(false)}
        />
      )}
    </div>
  );
}
