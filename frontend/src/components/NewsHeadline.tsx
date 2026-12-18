import { cn } from "../lib/cn";
import type { NewsItem } from "../types/dashboard";
import { IconExternalLink } from "./icons";

function newsHref(item: NewsItem): string | undefined {
  const raw = item.url || item.link;
  if (typeof raw !== "string") return;
  try {
    const url = new URL(raw);
    if (url.protocol === "https:" || url.protocol === "http:") return url.href;
  } catch {
    // A headline may still be useful without a usable destination.
  }
}

export function NewsHeadline({ item, inDrawer = false }: { item: NewsItem; inDrawer?: boolean }) {
  const href = newsHref(item);
  const className = cn(
    "text-xs text-content-secondary",
    inDrawer ? "py-1.5 leading-relaxed" : "truncate max-w-[240px]",
  );
  if (!href) return <span className={cn(className, "block")} title={item.title}>{item.title}</span>;

  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      title={inDrawer ? undefined : item.title}
      onClick={(event) => event.stopPropagation()}
      className={cn(
        className,
        "hover:text-accent-hover transition-colors",
        inDrawer ? "group/link flex items-start gap-2" : "block",
      )}
    >
      {inDrawer ? (
        <>
          <span className="flex-1">{item.title}</span>
          <IconExternalLink
            size={12}
            className="text-content-muted flex-shrink-0 mt-0.5 opacity-0 group-hover/link:opacity-100 transition-opacity"
          />
        </>
      ) : item.title}
    </a>
  );
}
