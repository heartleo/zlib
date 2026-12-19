import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { twMerge } from "tailwind-merge";
import type { ComponentProps } from "react";

const variants = cva(
  "inline-flex items-center justify-center gap-2 rounded-[10px] text-sm font-medium transition-colors duration-150 disabled:opacity-50 disabled:pointer-events-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)] touch-manipulation select-none",
  {
    variants: {
      variant: {
        default:
          "bg-[var(--accent-solid)] text-white shadow-[0_0_20px_var(--accent-glow)] hover:bg-[var(--accent-hover)]",
        outline:
          "border border-[var(--line-strong)] bg-[var(--panel-2)] text-[var(--text)] hover:bg-[var(--soft)] hover:border-[var(--accent-border)]",
        ghost: "text-[var(--muted)] hover:bg-[var(--soft)] hover:text-[var(--text)]",
        subtle:
          "bg-[var(--tint)] text-[var(--accent-text)] border border-[var(--tint-border)] hover:bg-[var(--tint-hover)]",
        danger:
          "border border-[var(--danger-border)] bg-[var(--danger-tint)] text-[var(--danger)] hover:brightness-110",
      },
      size: {
        default: "min-h-10 px-4 py-2",
        icon: "size-10",
        sm: "min-h-8 px-3 text-[13px]",
        xs: "min-h-7 px-2.5 text-xs rounded-[8px]",
      },
    },
    defaultVariants: { variant: "default", size: "default" },
  },
);

export function Button({
  className,
  variant,
  size,
  asChild,
  ...props
}: ComponentProps<"button"> &
  VariantProps<typeof variants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot : "button";
  return (
    <Comp
      className={twMerge(variants({ variant, size }), className)}
      {...props}
    />
  );
}
