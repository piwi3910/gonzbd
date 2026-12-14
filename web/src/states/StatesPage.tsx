import { Button } from "../ds/index.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import {
  DiskFull,
  EmptyQueue,
  ErrorAlert,
  LoadingBlock,
  NoServers,
  OfflineBanner,
  ToastList,
} from "./States.tsx";
import { Meter } from "../ds/index.ts";

function Block({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <section className="gz-state">
      <span className="az-eyebrow">{title}</span>
      <div className="az-card gz-state__card">{children}</div>
    </section>
  );
}

/** Reference sheet of the screen states (States.dc.html), built from the reusable pieces. */
export function StatesPage() {
  return (
    <>
      <PageHead
        eyebrow="Design reference"
        title="States"
        sub="How screens look when things are empty, loading, offline or full"
      />
      <div className="gz-grid2">
        <Block title="Empty queue · first run">
          <EmptyQueue onAdd={() => navigate("add")} />
        </Block>
        <Block title="No servers yet">
          <NoServers onAdd={() => navigate("servers")} />
        </Block>
      </div>
      <div className="gz-grid2">
        <Block title="Live updates lost">
          <OfflineBanner seconds={12} onRetry={() => undefined} />
          <div className="gz-dimmed">
            <Meter
              value={72}
              label="Blender.Open.Movie.Sprite.Fright.2160p"
              valueLabel={"72% · as of 15:04:51"}
            />
            <Meter
              value={41}
              label="Ubuntu.24.04.3.LTS.Desktop.amd64"
              valueLabel={"41% · as of 15:04:51"}
            />
          </div>
        </Block>
        <Block title="Intake paused · disk full">
          <DiskFull
            path="/downloads/incomplete"
            usedPercent={92}
            usedLabel="472 / 512 GB"
            detail="40 GB free, 41 GB needed by jobs in progress including extraction. Nothing was deleted. Downloads resume on their own above 12% free."
            actions={
              <Button variant="secondary" size="sm" icon="trash-2">
                Clean 18 GB of orphans
              </Button>
            }
            onResume={() => undefined}
            onPausePostProcessing={() => undefined}
            onChangeThreshold={() => undefined}
          />
        </Block>
      </div>
      <Block title="Loading">
        <LoadingBlock label={"Loading queue…"} />
      </Block>
      <div className="gz-grid2">
        <Block title="Server error">
          <ErrorAlert
            title="Couldn't save the server"
            action={
              <Button variant="ghost" size="sm">
                Details
              </Button>
            }
          >
            news.echo.example refused the login: 481 authentication rejected.
            Check the username and password; nothing was changed.
          </ErrorAlert>
        </Block>
        <Block title="Toasts">
          <ToastList
            toasts={[
              {
                id: "1",
                tone: "good",
                title: "Added 2 NZBs",
                body: "Agent.327 and Podcast W50 are queued · 1 duplicate skipped",
              },
              {
                id: "2",
                tone: "warn",
                title: "Bravo US slowed down",
                body: "Tuner reduced it to 40 connections after errors",
                action: (
                  <Button variant="ghost" size="sm">
                    Undo
                  </Button>
                ),
              },
              {
                id: "3",
                tone: "bad",
                title: "Elephants.Dream failed",
                body: "1.7% short after repair · media manager notified",
              },
            ]}
          />
        </Block>
      </div>
    </>
  );
}
