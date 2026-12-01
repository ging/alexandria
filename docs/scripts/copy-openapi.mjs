// Copies the OpenAPI documents from spec/openapi into public/openapi so the site serves them next to their viewers.
import { cpSync, mkdirSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const from = join(here, '..', '..', 'spec', 'openapi');
const to = join(here, '..', 'public', 'openapi');
mkdirSync(to, { recursive: true });
for (const file of readdirSync(from).filter((f) => f.endsWith('.yaml'))) {
  cpSync(join(from, file), join(to, file));
}
