export type Word = {text: string; start: number; end: number};

export type Clip = {
  src: string;
  speaker: string;
  kind: 'dispatch' | 'unit' | 'officer';
  at: number; // seconds since local midnight when the transmission started
  duration: number;
  words: Word[];
};

// Brand is the look of the intro, top bar, and end card. Every field is optional.
export type Brand = {
  name?: string;
  tagline?: string;
  logo?: string; // path under renderer/public, e.g. "logo.png"; omitted = no logo
  cta?: string; // button on the end card
  footer?: string; // small line under the button
};

export type Spec = {
  dir: string;
  badge: string;
  category: string;
  hook: string;
  title: string;
  place: string;
  city: string;
  date: string;
  outcome: string;
  status: string;
  map?: {src: string; width: number; height: number; pinX: number; pinY: number; credit: string};
  clips: Clip[];
  condensed?: {transmissions: number; minutes: number};
  brand?: Brand;
};

export const brandOf = (spec: Spec): Required<Omit<Brand, 'logo'>> & {logo: string} => ({
  name: spec.brand?.name ?? 'INCIDENT REEL',
  tagline: spec.brand?.tagline ?? 'Radio traffic, as it happens',
  logo: spec.brand?.logo ?? '',
  cta: spec.brand?.cta ?? 'Follow for live updates',
  footer: spec.brand?.footer ?? '',
});

export const FPS = 30;
export const INTRO = 2.6;
const LEAD = 0.45;
const GAP = 0.3;
const CARD = 1.0;
const CARD_AFTER = 120;
const FOUND = 4.8;
const END = 3.4;

export type Placed = Clip & {from: number; frames: number};
export type Jump = {from: number; frames: number; minutes: number};
export type Plan = {clips: Placed[]; jumps: Jump[]; found: number; end: number; total: number};

// plan lays the transmissions back to back, with a "minutes later" card where the radio went quiet.
export function plan(spec: Spec): Plan {
  const f = (s: number) => Math.round(s * FPS);
  let t = LEAD;
  const clips: Placed[] = [];
  const jumps: Jump[] = [];
  spec.clips.forEach((c, i) => {
    if (i > 0) {
      const prev = spec.clips[i - 1];
      const quiet = c.at - (prev.at + prev.duration);
      t += GAP;
      if (quiet >= CARD_AFTER) {
        jumps.push({from: f(t), frames: f(CARD), minutes: Math.max(1, Math.round((c.at - prev.at) / 60))});
        t += CARD;
      }
    }
    clips.push({...c, from: f(t), frames: f(c.duration)});
    t += c.duration;
  });
  const found = f(t + 0.4);
  const end = found + f(FOUND);
  return {clips, jumps, found, end, total: end + f(END)};
}

// span reads a length of radio time: "25 MIN", "4 HR 53 MIN".
export function span(minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (!h) return `${m} MIN`;
  return m ? `${h} HR ${m} MIN` : `${h} HR`;
}

export function clock(at: number): string {
  const h = Math.floor(at / 3600) % 24;
  const m = Math.floor(at / 60) % 60;
  return `${((h + 11) % 12) + 1}:${String(m).padStart(2, '0')} ${h < 12 ? 'AM' : 'PM'}`;
}
