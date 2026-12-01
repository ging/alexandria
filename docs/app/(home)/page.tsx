import Image from 'next/image';
import Link from 'next/link';
import banner from '@/public/banner.png';

const guides = [
  {
    title: 'Write a profile',
    text: 'Define the actions and constraints of the GreenCity space in YAML and compile them into a vocabulary, a JSON-LD context, a JSON Schema and SHACL shapes.',
    href: '/docs/tutorials/01-first-profile-dsl',
  },
  {
    title: 'Publish a release',
    text: 'Create a namespace, register a vocabulary, review a draft and follow the signed release to its public URLs.',
    href: '/docs/tutorials/02-hub-governance-lifecycle',
  },
  {
    title: 'Enforce it at a connector',
    text: 'Let an Edge Client keep a verified copy of the release and check the Dataspace Protocol messages that reach a connector.',
    href: '/docs/tutorials/03-edge-validation-sidecar',
  },
];

export default function HomePage() {
  return (
    <main className="mx-auto w-full max-w-5xl px-6 py-12 sm:py-16">
      <h1 className="text-4xl font-semibold tracking-tight sm:text-6xl">Alexandria Vocabulary Hub</h1>
      <p className="mt-5 max-w-2xl text-lg leading-relaxed text-fd-muted-foreground">
        A data space needs shared vocabularies, policy profiles and schemas that
        every participant reads the same way. Alexandria lets the space author them
        in YAML, release them under signed versions and publish them at stable URLs.
      </p>
      <div className="mt-7 flex flex-wrap items-center gap-5">
        <Link className="rounded-lg bg-fd-primary px-4 py-2 font-medium text-fd-primary-foreground" href="/docs/getting-started/quickstart">
          Run the demo
        </Link>
        <Link className="text-fd-primary underline underline-offset-4" href="/docs/vhub">
          Vocabulary Hub 0.4 reference
        </Link>
      </div>
      <Image src={banner} alt="" priority className="mt-10 h-auto w-full rounded-xl border border-fd-border" />
      <section className="mt-12" aria-labelledby="guides">
        <h2 id="guides" className="text-2xl font-semibold">Work through the GreenCity example</h2>
        <div className="mt-5 grid gap-6 sm:grid-cols-3">
          {guides.map((guide) => (
            <article key={guide.href} className="border-t border-fd-border pt-4">
              <h3 className="text-lg font-semibold">
                <Link href={guide.href} className="text-fd-primary underline underline-offset-4">{guide.title}</Link>
              </h3>
              <p className="mt-2 leading-relaxed text-fd-muted-foreground">{guide.text}</p>
            </article>
          ))}
        </div>
      </section>
      <p className="mt-10">
        <Link href="/docs" className="text-fd-primary underline underline-offset-4">Browse all documentation</Link>
      </p>
    </main>
  );
}
