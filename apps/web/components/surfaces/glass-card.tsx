import { Glass } from "./glass";

function GlassCard({ className, children, ...props }: React.ComponentProps<"div">) {
  return (
    <Glass variant="card" className={className} {...props}>
      {children}
    </Glass>
  );
}

export { GlassCard };
