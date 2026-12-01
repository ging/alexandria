import { renderMermaidSVG } from 'beautiful-mermaid';

export function Mermaid({ chart }: { chart: string }) {
  const description = chart.match(/^\s*%%\s+(.+)$/m)?.[1] ?? 'Mermaid diagram';
  const svg = renderMermaidSVG(chart, {
    bg: 'var(--color-fd-background)',
    fg: 'var(--color-fd-foreground)',
    transparent: true,
  });

  return (
    <div className="my-5 overflow-x-auto rounded-lg border border-fd-border p-3">
      <div
        role="img"
        aria-label={description}
        className="w-max min-w-full [&_svg]:mx-auto"
        dangerouslySetInnerHTML={{ __html: svg }}
      />
    </div>
  );
}
