import { Check, Copy, Download } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Button } from "~/components/button";
import { cn } from "~/lib/cn";

type CodeBlockProps = {
  /** The exact text people copy. */
  value: string;
  /** Accessible name, and the caption for the terminal variant. */
  label: string;
  /**
   * single:   one short value with Copy beside it (secrets, keys)
   * multiline: wraps, scrolls, Copy and Download (certificates)
   * terminal: sample output with no actions, labeled by its caption
   */
  variant?: "single" | "multiline" | "terminal";
  /** Suggested file name. Enables the Download button. */
  downloadName?: string;
  className?: string;
};

type CopyState = "idle" | "copied" | "failed";

export function CodeBlock({ value, label, variant = "single", downloadName, className }: CodeBlockProps) {
  const [copy, setCopy] = useState<CopyState>("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  async function onCopy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopy("copied");
    } catch {
      setCopy("failed");
    }
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setCopy("idle"), 2000);
  }

  function onDownload() {
    const url = URL.createObjectURL(new Blob([value.endsWith("\n") ? value : `${value}\n`], { type: "text/plain" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = downloadName ?? "download.txt";
    a.click();
    URL.revokeObjectURL(url);
  }

  const copyLabel = copy === "copied" ? "Copied" : copy === "failed" ? "Copy failed" : "Copy";

  if (variant === "terminal") {
    return (
      <figure className={cn("m-0", className)}>
        <figcaption className="mb-2 text-small text-ink-muted">{label}</figcaption>
        <pre
          tabIndex={0}
          aria-label={label}
          className="m-0 overflow-x-auto rounded-md border border-border bg-surface-subtle px-4 py-3 text-mono text-ink"
        >
          {value}
        </pre>
      </figure>
    );
  }

  const actions = (
    <div className={cn("flex gap-2", variant === "multiline" ? "max-sm:flex-col" : "shrink-0")}>
      <Button size="sm" variant="secondary" onClick={onCopy} className={variant === "multiline" ? "max-sm:w-full" : undefined}>
        {copy === "copied" ? <Check size={16} strokeWidth={1.5} aria-hidden="true" /> : <Copy size={16} strokeWidth={1.5} aria-hidden="true" />}
        {copyLabel}
      </Button>
      {downloadName ? (
        <Button size="sm" variant="secondary" onClick={onDownload} className="max-sm:w-full">
          <Download size={16} strokeWidth={1.5} aria-hidden="true" />
          Download
        </Button>
      ) : null}
    </div>
  );

  return (
    <div className={cn("flex flex-col gap-3", className)}>
      <div className={cn(variant === "single" && "flex items-center gap-3 max-sm:flex-col max-sm:items-stretch")}>
        <pre
          tabIndex={0}
          aria-label={label}
          className={cn(
            "m-0 min-w-0 flex-1 rounded-md bg-surface-subtle px-4 py-3 text-mono text-ink",
            variant === "multiline" ? "max-h-60 overflow-auto break-all whitespace-pre-wrap sm:max-h-80" : "overflow-x-auto whitespace-pre",
          )}
        >
          {value}
        </pre>
        {variant === "single" ? actions : null}
      </div>
      {variant === "multiline" ? actions : null}
      <span className="sr-only" role="status">
        {copy === "copied" ? "Copied to clipboard" : copy === "failed" ? "Copy failed. Select the text and copy it manually." : ""}
      </span>
    </div>
  );
}
