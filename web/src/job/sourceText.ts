import { t } from "../i18n/index.ts";
import type {
  ChecksumState,
  DebridSourceInfo,
  MirrorInfo,
} from "../api/types.ts";

export const unknown = () => t("job.source.web.unknown");

/** The text of a mirror state, a checksum state, what was sent to a service and what a service reports. */
export const mirrorState = (s: MirrorInfo["state"]) => {
  switch (s) {
    case "active":
      return t("job.source.mirror.active");
    case "standby":
      return t("job.source.mirror.standby");
    case "dropped":
      return t("job.source.mirror.dropped");
  }
};

export const checksumState = (s: ChecksumState) => {
  switch (s) {
    case "pending":
      return t("job.source.checksum.pending");
    case "verifying":
      return t("job.source.checksum.verifying");
    case "verified":
      return t("job.source.checksum.verified");
    case "mismatch":
      return t("job.source.checksum.mismatch");
  }
};

export const debridInput = (i: DebridSourceInfo["input"]) => {
  switch (i) {
    case "magnet":
      return t("job.source.debrid.input.magnet");
    case "torrent":
      return t("job.source.debrid.input.torrent");
    case "link":
      return t("job.source.debrid.input.link");
  }
};

export const debridStatus = (s: DebridSourceInfo["status"]) => {
  switch (s) {
    case "queued":
      return t("job.source.debrid.status.queued");
    case "downloading":
      return t("job.source.debrid.status.downloading");
    case "ready":
      return t("job.source.debrid.status.ready");
    default:
      return unknown();
  }
};
