import {useEffect, useState} from 'react';
import {continueRender, delayRender, staticFile} from 'remotion';

export const C = {
  bg: '#06080C',
  panel: '#0D1118',
  panel2: '#11161F',
  line: 'rgba(255,255,255,0.08)',
  lineStrong: 'rgba(255,255,255,0.16)',
  text: '#E9EDF4',
  soft: '#B9C2D0',
  muted: '#8590A3',
  accent: '#E0322B',
  police: '#5FD0FF',
  live: '#38E0A4',
  amber: '#FFA63D',
};

export const CATEGORY: Record<string, string> = {
  fire: '#FF5B2E',
  alarms: '#FFA63D',
  medical: '#FF6B8B',
  crashes: '#FFC53D',
  traffic: '#A6E35B',
  violence: '#FF4D6D',
  pursuits: '#FF4D6D',
  hazards: '#FFA63D',
  community: '#5FD0FF',
};

export const SPEAKER: Record<string, string> = {dispatch: C.police, unit: C.amber, officer: C.live};

export const F = {display: 'SpaceGrotesk', body: 'Inter', mono: 'JetBrainsMono'};

const FACES: [string, string, string][] = [
  ['Inter', '600', 'Inter-600.ttf'],
  ['Inter', '700', 'Inter-700.ttf'],
  ['SpaceGrotesk', '700', 'SpaceGrotesk-700.ttf'],
  ['JetBrainsMono', '600', 'JetBrainsMono-600.ttf'],
];

// useFonts holds the render until the bundled app fonts are loaded.
export function useFonts() {
  const [handle] = useState(() => delayRender('fonts'));
  useEffect(() => {
    Promise.all(
      FACES.map(([family, weight, file]) => new FontFace(family, `url(${staticFile(`fonts/${file}`)})`, {weight}).load()),
    ).then((faces) => {
      faces.forEach((f) => document.fonts.add(f));
      continueRender(handle);
    });
  }, [handle]);
}
