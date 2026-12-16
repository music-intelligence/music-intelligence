import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

const docs = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/docs' }),
  schema: z.object({
    title: z.string(),
    description: z.string(),
    /** Section of the spec this page belongs to. */
    part: z.enum(['overview', 'method', 'families', 'human', 'delivery', 'appendix']),
    /** Sort order within the whole spec. */
    order: z.number(),
    /** Short code shown in navigation, e.g. "C1". */
    code: z.string().optional(),
    /** Roadmap phase in which this capability is planned to launch. */
    phase: z.string().optional(),
  }),
});

export const collections = { docs };
