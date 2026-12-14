import React from 'react';
import {
  AbsoluteFill,
  Audio,
  Easing,
  Img,
  interpolate,
  Sequence,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from 'remotion';
import {useAudioData, visualizeAudio} from '@remotion/media-utils';
import {C, CATEGORY, F, SPEAKER, useFonts} from './theme';
import {brandOf, clock, FPS, INTRO, Placed, plan, Plan, span, Spec, Word} from './spec';

const W = 1080;
const PAD = 64;
const ease = Easing.bezier(0.22, 1, 0.36, 1);

const fade = (frame: number, from: number, len = 10) =>
  interpolate(frame, [from, from + len], [0, 1], {extrapolateLeft: 'clamp', extrapolateRight: 'clamp', easing: ease});

export const Reel: React.FC<{specUrl: string; spec?: Spec}> = ({spec}) => {
  useFonts();
  const frame = useCurrentFrame();
  if (!spec) return null;
  const p = plan(spec);
  const color = CATEGORY[spec.category] ?? C.accent;
  const introOut = Math.round(INTRO * FPS);
  const main = fade(frame, introOut - 12, 16);
  const endIn = fade(frame, p.end, 14);

  return (
    <AbsoluteFill style={{background: C.bg, fontFamily: F.body, color: C.text}}>
      {p.clips.map((c) => (
        <Sequence key={c.src} from={c.from} durationInFrames={c.frames}>
          <Audio src={staticFile(c.src)} />
        </Sequence>
      ))}

      <AbsoluteFill style={{opacity: main * (1 - endIn)}}>
        <Backdrop color={color} />
        <TopBar spec={spec} />
        <Highlights spec={spec} />
        <TitleRow spec={spec} color={color} />
        <MapCard spec={spec} p={p} color={color} />
        <Timeline spec={spec} p={p} color={color} />
        {p.clips.map((c, i) => {
          const until = i + 1 < p.clips.length ? p.clips[i + 1].from : p.found;
          return (
            <Sequence key={c.src} from={c.from} durationInFrames={until - c.from} layout="none">
              <ClipView clip={c} />
            </Sequence>
          );
        })}
        {p.jumps.map((j) => (
          <Sequence key={j.from} from={j.from - 4} durationInFrames={j.frames + 8} layout="none">
            <JumpCard minutes={j.minutes} frames={j.frames + 8} />
          </Sequence>
        ))}
        <Sequence from={p.found} durationInFrames={p.end - p.found + 14} layout="none">
          <Found spec={spec} />
        </Sequence>
      </AbsoluteFill>

      <Sequence durationInFrames={introOut + 6}>
        <Intro spec={spec} color={color} out={introOut} />
      </Sequence>
      <Sequence from={p.end}>
        <EndCard spec={spec} />
      </Sequence>
    </AbsoluteFill>
  );
};

const Backdrop: React.FC<{color: string}> = ({color}) => (
  <AbsoluteFill
    style={{
      background: `radial-gradient(1200px 700px at 50% -10%, ${color}22, transparent 60%), radial-gradient(900px 900px at 50% 110%, #0D111888, transparent 70%), ${C.bg}`,
    }}
  />
);

const Logo: React.FC<{size: number; src?: string}> = ({size, src}) =>
  src ? (
    <Img
      src={staticFile(src)}
      style={{width: size, height: size, borderRadius: size * 0.22, boxShadow: '0 8px 30px rgba(0,0,0,0.5)'}}
    />
  ) : null;

export const LiveDot: React.FC<{color: string; size?: number}> = ({color, size = 16}) => {
  const frame = useCurrentFrame();
  const pulse = (Math.sin((frame / FPS) * Math.PI * 2 * 0.9) + 1) / 2;
  return (
    <span
      style={{
        display: 'inline-block',
        width: size,
        height: size,
        borderRadius: size,
        background: color,
        boxShadow: `0 0 ${8 + pulse * 18}px ${color}`,
        opacity: 0.65 + pulse * 0.35,
      }}
    />
  );
};

const TopBar: React.FC<{spec: Spec}> = ({spec}) => {
  const b = brandOf(spec);
  return (
  <div style={{position: 'absolute', top: 84, left: PAD, display: 'flex', alignItems: 'center', gap: 26}}>
    <Logo size={104} src={b.logo} />
    <div>
      <div style={{fontFamily: F.display, fontWeight: 700, fontSize: 52, letterSpacing: 5, lineHeight: 1}}>{b.name.toUpperCase()}</div>
      <div
        style={{
          marginTop: 12,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          fontFamily: F.mono,
          fontWeight: 600,
          fontSize: 25,
          letterSpacing: 3,
          color: C.accent,
        }}
      >
        <LiveDot color={C.accent} size={14} /> RADIO AUDIO
      </div>
    </div>
  </div>
  );
};

// Highlights tells viewers this is a cut of a longer incident.
const Highlights: React.FC<{spec: Spec}> = ({spec}) => {
  if (!spec.condensed) return null;
  return (
    <div style={{position: 'absolute', top: 100, right: PAD, textAlign: 'right'}}>
      <div
        style={{
          display: 'inline-block',
          padding: '10px 20px',
          borderRadius: 999,
          border: `2px solid ${C.soft}55`,
          fontFamily: F.mono,
          fontWeight: 600,
          fontSize: 24,
          letterSpacing: 3,
          color: C.text,
        }}
      >
        HIGHLIGHTS
      </div>
      <div style={{marginTop: 10, fontFamily: F.mono, fontWeight: 600, fontSize: 21, letterSpacing: 1.5, color: C.muted}}>
        FROM {span(spec.condensed.minutes)} OF RADIO
      </div>
    </div>
  );
};

export const Badge: React.FC<{color: string; children: React.ReactNode; size?: number}> = ({color, children, size = 26}) => (
  <span
    style={{
      display: 'inline-flex',
      alignItems: 'center',
      gap: 12,
      padding: `${size * 0.38}px ${size * 0.75}px`,
      borderRadius: 999,
      background: `${color}26`,
      border: `2px solid ${color}88`,
      color,
      fontFamily: F.mono,
      fontWeight: 600,
      fontSize: size,
      letterSpacing: 2.5,
      textTransform: 'uppercase',
    }}
  >
    {children}
  </span>
);

const TitleRow: React.FC<{spec: Spec; color: string}> = ({spec, color}) => (
  <div style={{position: 'absolute', top: 236, left: PAD, right: PAD}}>
    <div style={{display: 'flex', alignItems: 'center', gap: 18}}>
      <Badge color={color}>
        <LiveDot color={color} size={12} />
        {spec.badge}
      </Badge>
      <span style={{fontFamily: F.mono, fontWeight: 600, fontSize: 25, color: C.muted, letterSpacing: 1.5}}>
        {spec.city.toUpperCase()} · {spec.date.toUpperCase()}
      </span>
    </div>
    <div style={{marginTop: 20, fontWeight: 700, fontSize: 44, lineHeight: 1.13, letterSpacing: -0.5}}>{spec.title}</div>
  </div>
);

// realTime maps a video frame to the incident's wall-clock time, gliding across cut silences.
function realTime(p: Plan, frame: number): number {
  const cs = p.clips;
  if (frame <= cs[0].from) return cs[0].at;
  for (let i = 0; i < cs.length; i++) {
    const c = cs[i];
    if (frame < c.from + c.frames) return c.at + (frame - c.from) / FPS;
    const next = cs[i + 1];
    if (!next) break;
    if (frame < next.from) {
      const k = interpolate(frame, [c.from + c.frames, next.from], [0, 1], {easing: Easing.inOut(Easing.cubic)});
      return c.at + c.duration + k * (next.at - c.at - c.duration);
    }
  }
  const last = cs[cs.length - 1];
  return last.at + last.duration;
}

const MapView: React.FC<{
  spec: Spec;
  width: number;
  height: number;
  pinAt: [number, number];
  scale: number;
  pin: string;
}> = ({spec, width, height, pinAt, scale, pin}) => {
  const frame = useCurrentFrame();
  const m = spec.map;
  const ring = (offset: number) => {
    const k = ((frame + offset) % 48) / 48;
    return (
      <div
        style={{
          position: 'absolute',
          left: pinAt[0] - 22,
          top: pinAt[1] - 22,
          width: 44,
          height: 44,
          borderRadius: 44,
          border: `4px solid ${pin}`,
          transform: `scale(${1 + k * 3.4})`,
          opacity: (1 - k) * 0.7,
        }}
      />
    );
  };
  return (
    <div style={{position: 'absolute', inset: 0, width, height, overflow: 'hidden', background: C.panel}}>
      {m ? (
        <Img
          src={staticFile(m.src)}
          style={{
            position: 'absolute',
            left: pinAt[0] - m.pinX,
            top: pinAt[1] - m.pinY,
            width: m.width,
            height: m.height,
            transformOrigin: `${m.pinX}px ${m.pinY}px`,
            transform: `scale(${scale})`,
            filter: 'brightness(0.8) saturate(0.85) contrast(1.08)',
          }}
        />
      ) : (
        <div
          style={{
            position: 'absolute',
            inset: -200,
            transformOrigin: `${pinAt[0] + 200}px ${pinAt[1] + 200}px`,
            transform: `scale(${scale})`,
            backgroundImage:
              'linear-gradient(rgba(95,208,255,0.07) 2px, transparent 2px), linear-gradient(90deg, rgba(95,208,255,0.07) 2px, transparent 2px)',
            backgroundSize: '80px 80px',
          }}
        />
      )}
      <div
        style={{
          position: 'absolute',
          inset: 0,
          background: `radial-gradient(circle at ${pinAt[0]}px ${pinAt[1]}px, ${pin}1f, transparent 340px)`,
        }}
      />
      {ring(0)}
      {ring(24)}
      <div
        style={{
          position: 'absolute',
          left: pinAt[0] - 17,
          top: pinAt[1] - 17,
          width: 34,
          height: 34,
          borderRadius: 34,
          background: pin,
          border: '5px solid white',
          boxShadow: `0 0 26px ${pin}`,
        }}
      />
    </div>
  );
};

const MAP_TOP = 444;
const MAP_H = 530;

const MapCard: React.FC<{spec: Spec; p: Plan; color: string}> = ({spec, p, color}) => {
  const frame = useCurrentFrame();
  const done = frame >= p.found;
  const pin = done ? C.live : color;
  const scale = interpolate(frame, [0, p.end], [1.18, 1.42]);
  const w = W - PAD * 2;
  return (
    <div
      style={{
        position: 'absolute',
        top: MAP_TOP,
        left: PAD,
        width: w,
        height: MAP_H,
        borderRadius: 36,
        overflow: 'hidden',
        border: `2px solid ${C.lineStrong}`,
        boxShadow: '0 30px 80px rgba(0,0,0,0.55)',
      }}
    >
      <MapView spec={spec} width={w} height={MAP_H} pinAt={[w / 2, MAP_H / 2 - 10]} scale={scale} pin={pin} />
      <div
        style={{
          position: 'absolute',
          inset: 0,
          background: 'linear-gradient(180deg, rgba(6,8,12,0.55) 0%, transparent 28%, transparent 62%, rgba(6,8,12,0.85) 100%)',
        }}
      />
      <div style={{position: 'absolute', top: 26, right: 26}}>
        <Chip>
          <LiveDot color={done ? C.live : C.accent} size={12} />
          <span style={{fontFamily: F.mono, fontWeight: 600, fontSize: 30}}>{clock(realTime(p, frame))}</span>
        </Chip>
      </div>
      {done ? (
        <div style={{position: 'absolute', top: 26, left: 26, opacity: fade(frame, p.found, 8)}}>
          <Badge color={C.live} size={24}>
            ✓ {spec.status}
          </Badge>
        </div>
      ) : null}
      <div style={{position: 'absolute', left: 30, bottom: 26, display: 'flex', alignItems: 'center', gap: 14}}>
        <PinIcon color={pin} />
        <span style={{fontWeight: 700, fontSize: 36, textShadow: '0 2px 12px rgba(0,0,0,0.8)'}}>{spec.place}</span>
      </div>
      {spec.map ? (
        <div style={{position: 'absolute', right: 22, bottom: 12, fontSize: 15, color: 'rgba(255,255,255,0.45)'}}>
          {spec.map.credit}
        </div>
      ) : null}
    </div>
  );
};

const Chip: React.FC<{children: React.ReactNode}> = ({children}) => (
  <div
    style={{
      display: 'flex',
      alignItems: 'center',
      gap: 14,
      padding: '12px 22px',
      borderRadius: 999,
      background: 'rgba(6,8,12,0.78)',
      border: `2px solid ${C.lineStrong}`,
    }}
  >
    {children}
  </div>
);

const PinIcon: React.FC<{color: string; size?: number}> = ({color, size = 34}) => (
  <svg width={size} height={size * 1.25} viewBox="0 0 24 30">
    <path d="M12 0C5.4 0 0 5.3 0 11.9 0 20.8 12 30 12 30s12-9.2 12-18.1C24 5.3 18.6 0 12 0z" fill={color} />
    <circle cx="12" cy="11.5" r="4.6" fill="#06080C" />
  </svg>
);

const TL_TOP = 1000;

const Timeline: React.FC<{spec: Spec; p: Plan; color: string}> = ({p, color}) => {
  const frame = useCurrentFrame();
  const first = p.clips[0].at;
  const lastClip = p.clips[p.clips.length - 1];
  const last = lastClip.at + lastClip.duration;
  const x = (t: number) => ((t - first) / (last - first)) * 100;
  const now = x(realTime(p, frame));
  return (
    <div style={{position: 'absolute', top: TL_TOP, left: PAD, right: PAD}}>
      <div style={{position: 'relative', height: 10, borderRadius: 10, background: C.line, marginTop: 12}}>
        <div
          style={{
            position: 'absolute',
            left: 0,
            top: 0,
            bottom: 0,
            width: `${now}%`,
            borderRadius: 10,
            background: `linear-gradient(90deg, ${color}66, ${color})`,
            boxShadow: `0 0 18px ${color}88`,
          }}
        />
        {p.clips.map((c) => {
          const heard = frame >= c.from;
          return (
            <div
              key={c.src}
              style={{
                position: 'absolute',
                left: `${x(c.at)}%`,
                top: 5,
                width: 20,
                height: 20,
                marginLeft: -10,
                marginTop: -10,
                borderRadius: 20,
                background: heard ? SPEAKER[c.kind] : C.panel2,
                border: `3px solid ${heard ? C.bg : C.lineStrong}`,
              }}
            />
          );
        })}
      </div>
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          marginTop: 16,
          fontFamily: F.mono,
          fontWeight: 600,
          fontSize: 23,
          color: C.muted,
        }}
      >
        <span>{clock(first)}</span>
        <span>{clock(last)}</span>
      </div>
    </div>
  );
};

const WAVE_TOP = 1090;
const BARS = 40;

const Waveform: React.FC<{clip: Placed}> = ({clip}) => {
  const frame = useCurrentFrame();
  const audio = useAudioData(staticFile(clip.src));
  const playing = frame < clip.frames;
  const raw =
    audio && playing
      ? visualizeAudio({fps: FPS, frame, audioData: audio, numberOfSamples: 64, optimizeFor: 'speed'}).slice(1, BARS / 2 + 1)
      : new Array(BARS / 2).fill(0);
  const half = raw.map((v) => Math.min(1, Math.pow(v * 9, 0.6)));
  const bars = [...[...half].reverse(), ...half];
  const color = SPEAKER[clip.kind];
  return (
    <div
      style={{
        position: 'absolute',
        top: WAVE_TOP,
        left: PAD,
        right: PAD,
        height: 110,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
      }}
    >
      {bars.map((v, i) => (
        <div
          key={i}
          style={{
            width: 12,
            height: 10 + v * 100,
            borderRadius: 8,
            background: color,
            opacity: 0.35 + v * 0.65,
            boxShadow: v > 0.4 ? `0 0 14px ${color}88` : undefined,
          }}
        />
      ))}
    </div>
  );
};

type Page = Word[];

function pages(words: Word[]): Page[] {
  const out: Page[] = [];
  let cur: Word[] = [];
  words.forEach((w, i) => {
    cur.push(w);
    const next = words[i + 1];
    const sentenceEnd = /[.?!]$/.test(w.text);
    const pause = next ? next.start - w.end > 0.6 : true;
    if (!next || cur.length >= 9 || (sentenceEnd && cur.length >= 3) || (pause && cur.length >= 4)) {
      out.push(cur);
      cur = [];
    }
  });
  return out;
}

const CAP_TOP = 1290;

const ClipView: React.FC<{clip: Placed}> = ({clip}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const t = frame / fps;
  const ps = pages(clip.words);
  let idx = 0;
  ps.forEach((pg, i) => {
    if (t >= pg[0].start - 0.08) idx = i;
  });
  const page = ps[idx];
  const pageFrame = Math.max(0, Math.round((page[0].start - 0.08) * fps));
  const enter = spring({frame: frame - pageFrame, fps, config: {damping: 200}, durationInFrames: 9});
  const color = SPEAKER[clip.kind];
  const head = spring({frame, fps, config: {damping: 200}, durationInFrames: 10});
  return (
    <>
      <Waveform clip={clip} />
      <div
        style={{
          position: 'absolute',
          top: 1226,
          left: PAD + 6,
          display: 'flex',
          alignItems: 'center',
          gap: 16,
          opacity: head,
          transform: `translateX(${(1 - head) * -30}px)`,
        }}
      >
        <span style={{width: 14, height: 14, borderRadius: 14, background: color, boxShadow: `0 0 14px ${color}`}} />
        <span style={{fontFamily: F.display, fontWeight: 700, fontSize: 34, letterSpacing: 4, color}}>
          {clip.speaker.toUpperCase()}
        </span>
        <span style={{fontFamily: F.mono, fontWeight: 600, fontSize: 25, color: C.muted}}>{clock(clip.at)}</span>
      </div>
      <div
        style={{
          position: 'absolute',
          top: CAP_TOP,
          left: PAD + 6,
          width: 830,
          fontWeight: 700,
          fontSize: 60,
          lineHeight: 1.22,
          letterSpacing: -0.6,
          opacity: enter,
          transform: `translateY(${(1 - enter) * 24}px)`,
        }}
      >
        {page.map((w, i) => {
          const spoken = t >= w.start;
          const next = page[i + 1];
          const now = spoken && (!next || t < next.start) && t < w.end + 0.35;
          const pop = now ? spring({frame: frame - Math.round(w.start * fps), fps, config: {damping: 14, stiffness: 220}, durationInFrames: 8}) : 0;
          return (
            <span
              key={i}
              style={{
                display: 'inline-block',
                marginRight: 16,
                color: now ? C.amber : spoken ? C.text : 'rgba(233,237,244,0.26)',
                transform: `scale(${1 + pop * 0.06})`,
                textShadow: now ? `0 0 24px ${C.amber}66` : undefined,
              }}
            >
              {w.text}
            </span>
          );
        })}
      </div>
    </>
  );
};

const CoverPanel: React.FC<{opacity: number; children?: React.ReactNode}> = ({opacity, children}) => (
  <div
    style={{
      position: 'absolute',
      top: WAVE_TOP - 10,
      left: 0,
      right: 0,
      height: 1560 - WAVE_TOP,
      background: C.bg,
      opacity,
    }}
  >
    {children}
  </div>
);

const JumpCard: React.FC<{minutes: number; frames: number}> = ({minutes, frames}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const inn = spring({frame, fps, config: {damping: 200}, durationInFrames: 8});
  const out = interpolate(frame, [frames - 7, frames], [0, 1], {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'});
  return (
    <CoverPanel opacity={inn * (1 - out)}>
      <div
        style={{
          position: 'absolute',
          top: 170,
          left: 0,
          right: 0,
          textAlign: 'center',
          transform: `translateX(${(1 - inn) * 80 - out * 80}px)`,
        }}
      >
        <div style={{fontFamily: F.mono, fontWeight: 600, fontSize: 28, letterSpacing: 6, color: C.muted}}>RADIO QUIET</div>
        <div style={{fontFamily: F.display, fontWeight: 700, fontSize: 96, letterSpacing: 2, marginTop: 10}}>
          {minutes} MIN LATER
        </div>
        <div style={{margin: '26px auto 0', width: 120, height: 6, borderRadius: 6, background: C.accent}} />
      </div>
    </CoverPanel>
  );
};

const Found: React.FC<{spec: Spec}> = ({spec}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const inn = spring({frame, fps, config: {damping: 200}, durationInFrames: 12});
  return (
    <CoverPanel opacity={inn}>
      <div style={{position: 'absolute', top: 70, left: PAD + 6, right: PAD + 60, transform: `translateY(${(1 - inn) * 30}px)`}}>
        <Badge color={C.live} size={28}>
          ✓ Outcome
        </Badge>
        <div style={{marginTop: 34, fontWeight: 700, fontSize: 58, lineHeight: 1.22, letterSpacing: -0.5}}>{spec.outcome}</div>
        {spec.condensed && (
          <div style={{marginTop: 40, opacity: fade(frame, 14, 12)}}>
            <div style={{fontSize: 32, fontWeight: 600, color: C.soft}}>
              Highlights from {spec.condensed.transmissions} transmissions over {span(spec.condensed.minutes).toLowerCase()}
            </div>
          </div>
        )}
      </div>
    </CoverPanel>
  );
};

const Intro: React.FC<{spec: Spec; color: string; out: number}> = ({spec, color, out}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const opacity = interpolate(frame, [out - 12, out + 4], [1, 0], {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'});
  const scale = interpolate(frame, [0, out], [1.6, 1.25], {easing: ease, extrapolateRight: 'clamp'});
  const badge = spring({frame: frame - 3, fps, config: {damping: 12, stiffness: 180}});
  const hook = spring({frame: frame - 8, fps, config: {damping: 200}, durationInFrames: 14});
  const sub = fade(frame, 18, 12);
  const first = spec.clips[0];
  return (
    <AbsoluteFill style={{opacity, background: C.bg}}>
      <MapView spec={spec} width={1080} height={1920} pinAt={[540, 640]} scale={scale} pin={color} />
      <AbsoluteFill
        style={{
          background: 'linear-gradient(180deg, rgba(6,8,12,0.75) 0%, rgba(6,8,12,0.05) 22%, rgba(6,8,12,0.2) 42%, rgba(6,8,12,0.94) 62%, #06080C 100%)',
        }}
      />
      <div style={{position: 'absolute', top: 84, left: PAD, display: 'flex', alignItems: 'center', gap: 22}}>
        <Logo size={84} src={brandOf(spec).logo} />
        <span style={{fontFamily: F.display, fontWeight: 700, fontSize: 44, letterSpacing: 5}}>{brandOf(spec).name.toUpperCase()}</span>
      </div>
      <div style={{position: 'absolute', top: 1010, left: PAD, right: PAD + 40}}>
        <div style={{transform: `scale(${0.6 + badge * 0.4})`, transformOrigin: 'left center', opacity: Math.min(1, badge * 1.5)}}>
          <Badge color={color} size={34}>
            <LiveDot color={color} size={16} />
            {spec.badge}
          </Badge>
        </div>
        <div
          style={{
            marginTop: 34,
            fontFamily: F.display,
            fontWeight: 700,
            fontSize: 104,
            lineHeight: 1.02,
            letterSpacing: -2,
            opacity: hook,
            transform: `translateY(${(1 - hook) * 40}px)`,
          }}
        >
          {spec.hook}
        </div>
        <div
          style={{
            marginTop: 30,
            fontFamily: F.mono,
            fontWeight: 600,
            fontSize: 30,
            letterSpacing: 2,
            color: C.soft,
            opacity: sub,
          }}
        >
          {spec.city.toUpperCase()} · {spec.date.toUpperCase()} · {clock(first.at)}
        </div>
      </div>
    </AbsoluteFill>
  );
};

const EndCard: React.FC<{spec: Spec}> = ({spec}) => {
  const frame = useCurrentFrame();
  const {fps} = useVideoConfig();
  const a = spring({frame, fps, config: {damping: 200}, durationInFrames: 14});
  const b = spring({frame: frame - 6, fps, config: {damping: 200}, durationInFrames: 14});
  const c = spring({frame: frame - 12, fps, config: {damping: 200}, durationInFrames: 14});
  return (
    <AbsoluteFill
      style={{
        opacity: a,
        background: `radial-gradient(900px 700px at 50% 35%, ${C.accent}22, transparent 65%), ${C.bg}`,
        alignItems: 'center',
        textAlign: 'center',
      }}
    >
      <div style={{marginTop: 470, transform: `scale(${0.85 + a * 0.15})`}}>
        <Logo size={250} src={brandOf(spec).logo} />
      </div>
      <div style={{marginTop: 50, fontFamily: F.display, fontWeight: 700, fontSize: 104, letterSpacing: 8, opacity: b}}>
        {brandOf(spec).name.toUpperCase()}
      </div>
      <div style={{marginTop: 14, fontWeight: 600, fontSize: 40, color: C.soft, opacity: b}}>
        {brandOf(spec).tagline}
      </div>
      <div style={{marginTop: 64, opacity: c, transform: `translateY(${(1 - c) * 20}px)`}}>
        <div
          style={{
            display: 'inline-block',
            padding: '22px 54px',
            borderRadius: 999,
            background: C.accent,
            fontWeight: 700,
            fontSize: 42,
            boxShadow: `0 12px 40px ${C.accent}66`,
          }}
        >
          {brandOf(spec).cta}
        </div>
        {brandOf(spec).footer && (
          <div style={{marginTop: 56, fontSize: 32, color: C.muted, fontWeight: 600}}>{brandOf(spec).footer}</div>
        )}
      </div>
    </AbsoluteFill>
  );
};
