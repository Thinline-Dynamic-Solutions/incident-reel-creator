import {Composition, staticFile} from 'remotion';
import {Reel} from './Reel';
import {FPS, plan, Spec} from './spec';

type Props = {specUrl: string; spec?: Spec};

export const Root = () => (
  <Composition
    id="IncidentReel"
    component={Reel}
    width={1080}
    height={1920}
    fps={FPS}
    durationInFrames={FPS * 60}
    defaultProps={{specUrl: 'incidents/example/reel.json'} as Props}
    calculateMetadata={async ({props}) => {
      const spec: Spec = props.spec ?? (await (await fetch(staticFile(props.specUrl))).json());
      return {durationInFrames: plan(spec).total, props: {...props, spec}};
    }}
  />
);
