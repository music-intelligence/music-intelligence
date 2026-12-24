import { expect, test } from 'bun:test';
import { check, holds, type Draft } from '../src/news.ts';

const now = Date.parse('2026-12-24T08:00:00Z');
const story = (o: Partial<Draft> = {}): Draft => ({
	title: 'Acme releases Song-1', text: 'It did.', section: 'models', source_name: 'Acme', source_url: 'https://acme.example/song-1', when: '2026-12-23T12:00:00Z', ...o
});

test('a dated, recent story goes live', () => {
	expect(check(story({ lead: 3 }))).toEqual([]);
	expect(holds(story(), now)).toEqual([]);
	expect(holds(story({ when: '2026-12-24T12:00:00Z' }), now)).toEqual([]); // noon today
});

test('a story waits for an editor when it asks for one, or has no recent date', () => {
	expect(holds(story({ review: 'Two sources disagree.' }), now)).toEqual(['Two sources disagree.']);
	expect(holds(story({ when: undefined }), now)).toHaveLength(1);
	expect(holds(story({ when: '2026-12-10T12:00:00Z' }), now)).toHaveLength(1);
	expect(holds(story({ when: '2026-12-30T12:00:00Z' }), now)).toHaveLength(1);
});
