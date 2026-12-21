import { Spinner } from "components";
import { Notification, PageTitle, Tag } from "components/ui";
import { useFeatureChangeTimes, useIncidentMessages, useIncidentResources } from "api";
import type { Resource, ResourceFormation, ResourceStatus } from "api";
import { BabsIcon, BabsIconProvider } from "@f-eld-ch/babs-react";
import { useBabsIcons } from "components/babs/useBabsIcons";
import { Map as IncidentMap } from "views/map";
import { FilterableMessageStack } from "views/journal/FilterableMessageStack";
import JournalMessage from "views/journal/Message";
import { CasualtyList } from "views/casualties/CasualtyList";
import { ZERO_CASUALTIES, addCasualties, type CasualtyTotals } from "views/casualties/categories";
import { useParams } from "react-router";
import { useTranslation } from "react-i18next";
import type { Message } from "types/journal";
import { clsx } from "clsx";
import dayjs from "dayjs";
import { useCallback, useContext, useState } from "react";
import { PriorityStatus } from "types";
import { buildMessageList } from "views/journal/listUtils";
import { IncidentContext } from "utils";
import { TimelineSlider } from "views/map/controls/TimelineSlider";
import { useFeatureMessageIds } from "views/map/useFeatureMessageIds";
import { deployedPersonnel } from "views/resource/personnel";
import { DashboardTour } from "./dashboardTour";

const RESOURCE_STATUS_ORDER: ResourceStatus[] = [
  "AUFGEBOTEN",
  "EINSATZBEREIT",
  "EINGESETZT",
  "ABGELOEST",
];
const FORMATION_ORDER: ResourceFormation[] = ["FW", "SAN", "POL", "ZS", "TECHNB", "ARMEE", "OTHER"];
const FORMATION_ICON: Record<ResourceFormation, string> = {
  FW: "4702",
  SAN: "4703",
  ZS: "4704",
  POL: "4701",
  TECHNB: "4705",
  ARMEE: "4706",
  OTHER: "4802",
};

type ResourcesData = Extract<ReturnType<typeof useIncidentResources>, { status: "ready" }>["data"];

function casualtyTotals(data: ResourcesData): CasualtyTotals {
  const ownTotals = data.schadenplaetze
    .filter((sp) => !sp.isMerged)
    .reduce((acc, sp) => addCasualties(acc, sp.casualties), ZERO_CASUALTIES);
  const childTotals = data.childIncidents.reduce(
    (acc, child) => addCasualties(acc, child.casualties),
    ZERO_CASUALTIES,
  );

  return addCasualties(ownTotals, childTotals);
}

function resourcesByFormation(resources: Resource[]) {
  return FORMATION_ORDER.map((formation) => ({
    formation,
    resources: resources.filter(
      (resource) => resource.formation === formation && resource.status !== "ABGELOEST",
    ),
  })).filter((group) => group.resources.length > 0);
}

/**
 * What the KPI column has to show, so that empty blocks and, when both are empty, the whole column
 * can be left out. A past view does not fetch the records flag, so there non-zero totals count as
 * recorded.
 */
function kpiSummary(data: ResourcesData) {
  const casualties = casualtyTotals(data);
  const hasCasualties =
    data.hasCasualtyRecords ||
    data.childIncidents.some((child) => child.hasCasualtyRecords) ||
    Object.values(casualties).some((count) => count !== 0);

  return {
    casualties,
    hasCasualties,
    formationGroups: resourcesByFormation(data.resources),
  };
}

function personnelByStatus(resources: Resource[]) {
  return RESOURCE_STATUS_ORDER.map((status) => ({
    status,
    total: resources
      .filter((resource) => resource.status === status)
      .reduce((sum, resource) => sum + resource.personnelCount, 0),
  })).filter((row) => row.total > 0);
}

function PriorityMessageStack({
  messages,
  selectedMessageId,
  onSelect,
  focusMessageIds,
  onClearFocus,
}: {
  messages: Message[];
  selectedMessageId: string | undefined;
  onSelect: (id: string | undefined) => void;
  /** Messages of the feature selected on the map; they replace the stack's own filters. */
  focusMessageIds: string[] | undefined;
  onClearFocus: () => void;
}) {
  return (
    <section className="flex min-h-0 flex-col overflow-hidden">
      <FilterableMessageStack
        messages={messages}
        effectiveId={selectedMessageId}
        onSelect={onSelect}
        initialFilters={{ highPriority: true }}
        enabledFilters={{ untriaged: false, mine: false }}
        baseFilter={{ triage: "triaged_only" }}
        focusMessageIds={focusMessageIds}
        onClearFocus={onClearFocus}
        className="min-h-0 w-full flex-1 shrink"
      />
    </section>
  );
}

function DashboardKpis({
  resourcesResult,
  iconsLoaded,
}: {
  resourcesResult: ReturnType<typeof useIncidentResources>;
  iconsLoaded: boolean;
}) {
  const { t } = useTranslation();

  if (resourcesResult.status === "loading") return <Spinner />;
  if (resourcesResult.status === "error") {
    return (
      <Notification variant="danger">{t(`errors.${resourcesResult.error.code}`)}</Notification>
    );
  }

  const { casualties, hasCasualties, formationGroups } = kpiSummary(resourcesResult.data);

  return (
    <aside
      aria-busy={resourcesResult.isRefreshing}
      className={clsx(
        "flex min-h-0 flex-col gap-3 overflow-y-auto transition-opacity duration-300",
        // The previous values stay in place, dimmed, until the new ones fade in.
        resourcesResult.isRefreshing && "opacity-50",
      )}
    >
      <section className="rounded border border-border bg-bg-elevated p-3">
        <h2 className="mb-3 text-sm font-semibold text-fg">{t("casualties.overview")}</h2>
        {hasCasualties ? (
          <CasualtyList totals={casualties} iconsLoaded={iconsLoaded} />
        ) : (
          <p className="text-sm text-fg-muted">{t("casualties.none")}</p>
        )}
      </section>

      {formationGroups.length > 0 && (
        <section className="rounded border border-border bg-bg-elevated p-3">
          <h2 className="mb-3 text-sm font-semibold text-fg">{t("resources")}</h2>
          <div className="space-y-2">
            {formationGroups.map((group) => (
              <div key={group.formation} className="rounded border border-border p-2">
                <div className="flex items-center gap-2">
                  <span className="min-w-0 flex-1 truncate text-xs font-semibold text-fg">
                    {t(`resource.formation.${group.formation}`)}
                  </span>
                  <span className="flex shrink-0 items-center gap-1.5">
                    <span className="flex h-8 w-8 items-center justify-center">
                      {iconsLoaded ? (
                        <BabsIcon
                          icon={FORMATION_ICON[group.formation]}
                          size={24}
                          fallback={null}
                        />
                      ) : null}
                    </span>
                    <span className="text-lg font-bold text-fg tabular-nums">
                      {deployedPersonnel(group.resources)}
                    </span>
                  </span>
                </div>
                <div className="mt-2 flex flex-wrap gap-1">
                  {personnelByStatus(group.resources).map((row) => (
                    <Tag key={row.status} light size="sm">
                      {row.total} {t(`resource.status.${row.status}`)}
                    </Tag>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </aside>
  );
}

/** How often the map changes are re-read for the timeline; in step with the dashboard map. */
const TIMELINE_REFRESH_MS = 10_000;

export default function Dashboard() {
  const { incidentId } = useParams();
  const { t, i18n } = useTranslation();
  // The point in time the whole dashboard shows; undefined is live.
  const [asOf, setAsOf] = useState<Date | undefined>();
  const resourcesResult = useIncidentResources(incidentId, asOf);
  const messagesResult = useIncidentMessages(incidentId ?? "");
  const { state: incidentState } = useContext(IncidentContext);
  // The feature selected on the map: its messages take over the stack until it is deselected.
  const [focusFeature, setFocusFeature] = useState<
    { id: string; incidentId?: string } | undefined
  >();
  const focusFeatureId = focusFeature?.id;
  const selectFeature = useCallback(
    (id: string | undefined, sourceIncidentId?: string) =>
      setFocusFeature(id === undefined ? undefined : { id, incidentId: sourceIncidentId }),
    [],
  );
  // In a parent incident the map shows the layers of its sub-incidents: the messages of such a
  // feature are in the incident that drew it, not in the one being viewed.
  const foreignIncidentId =
    focusFeature?.incidentId !== undefined && focusFeature.incidentId !== incidentId
      ? focusFeature.incidentId
      : undefined;
  const foreignMessagesResult = useIncidentMessages(foreignIncidentId ?? "", {
    skip: foreignIncidentId === undefined,
  });
  const [deselectToken, setDeselectToken] = useState(0);
  const featureMessageIds = useFeatureMessageIds(focusFeatureId);
  const iconsLoaded = useBabsIcons();
  // Tracks a user's explicit selection together with the key message that was
  // active when they made it. If a new key message arrives (keyId changes),
  // the override is invalidated and we fall back to the latest key message.
  // selectedId === null means the user explicitly deselected.
  const [userOverride, setUserOverride] = useState<{
    keyId: string | undefined;
    selectedId: string | null;
  } | null>(null);

  // Messages that existed at the shown point in time; later ones appear as the slider moves on.
  const allMessages = (
    messagesResult.status === "ready" ? messagesResult.data.messages : []
  ).filter((message) => asOf === undefined || message.time.getTime() <= asOf.getTime());

  // Messages carry the time of the event they report, which can precede the incident's record
  // (recorded late), so the slider starts at the earliest of the two.
  const earliestMessage = (
    messagesResult.status === "ready" ? messagesResult.data.messages : []
  ).reduce<Date | undefined>(
    (earliest, message) =>
      earliest === undefined || message.time < earliest ? message.time : earliest,
    undefined,
  );
  // One timeline for the whole dashboard, whichever layer the map is showing: key messages and
  // every change on any layer. It does not depend on the point in time being shown either, so the
  // slider keeps its range and ticks while it is moved.
  const featureTimes = useFeatureChangeTimes(incidentId, { pollInterval: TIMELINE_REFRESH_MS });
  const timelineStart = [
    incidentState.incident?.createdAt,
    earliestMessage,
    ...(featureTimes.length > 0 ? [new Date(Math.min(...featureTimes))] : []),
  ]
    .filter((date): date is Date => date !== undefined)
    .reduce<Date | undefined>(
      (earliest, date) => (earliest === undefined || date < earliest ? date : earliest),
      undefined,
    );
  const tickTimes = [
    ...buildMessageList(messagesResult.status === "ready" ? messagesResult.data.messages : [], {
      triage: "triaged_only",
      priority: PriorityStatus.High,
      assignment: "all",
      author: "all",
    }).map((message) => message.time.getTime()),
    ...featureTimes,
  ];

  const keyMessages = buildMessageList(allMessages, {
    triage: "triaged_only",
    priority: PriorityStatus.High,
    assignment: "all",
    author: "all",
  });

  const latestKeyMessage = keyMessages[0];

  const latestKeyMessageId = latestKeyMessage?.id;

  // Auto-select only if the latest key message arrived within the last 30 minutes of the shown
  // point in time. dayjs() is evaluated on each render; messagesResult updates keep this fresh.
  const isLatestStale =
    latestKeyMessage != null && dayjs(asOf).diff(dayjs(latestKeyMessage.time), "minute") > 30;

  // With a feature selected the newest of its messages is shown, unless one was picked in the stack.
  const [focusPick, setFocusPick] = useState<{ featureId: string; messageId: string } | null>(null);
  // By default the stack lists this incident's messages. Only the messages of a feature selected
  // on the map come from the incident that drew it, which in a parent incident can be a sub-incident.
  const stackMessages =
    foreignIncidentId !== undefined && featureMessageIds !== undefined
      ? (foreignMessagesResult.status === "ready"
          ? foreignMessagesResult.data.messages
          : []
        ).filter((message) => asOf === undefined || message.time.getTime() <= asOf.getTime())
      : allMessages;
  const focusedMessages =
    featureMessageIds === undefined
      ? undefined
      : buildMessageList(
          stackMessages.filter((message) => featureMessageIds.includes(message.id)),
          { triage: "all", priority: "all", assignment: "all", author: "all" },
        );

  const effectiveSelectedId = (() => {
    if (focusedMessages !== undefined) {
      const picked =
        focusPick?.featureId === focusFeatureId
          ? focusedMessages.find((message) => message.id === focusPick?.messageId)
          : undefined;

      return (picked ?? focusedMessages[0])?.id;
    }

    if (userOverride !== null && userOverride.keyId === latestKeyMessageId) {
      // Honour explicit user selection or explicit deselection (null).
      return userOverride.selectedId ?? undefined;
    }
    // Auto-select: skip if the message is older than 30 minutes.
    return isLatestStale ? undefined : latestKeyMessageId;
  })();

  const handleSelect = (id: string | undefined) => {
    if (focusedMessages !== undefined && focusFeatureId !== undefined) {
      setFocusPick(id === undefined ? null : { featureId: focusFeatureId, messageId: id });
      return;
    }

    setUserOverride({ keyId: latestKeyMessageId, selectedId: id ?? null });
  };

  const clearFocus = () => {
    setFocusFeature(undefined);
    setDeselectToken((token) => token + 1);
  };

  const title =
    resourcesResult.status === "ready"
      ? `${t("incident")} ${resourcesResult.data.incidentName}`
      : t("dashboard.title");

  if (!incidentId) return <Spinner />;

  const selectedMessage = stackMessages.find((message) => message.id === effectiveSelectedId);

  // Nothing to put in the KPI column once it is known that there are neither casualties nor
  // resources: the map then takes the space. Until loaded, the column shows its spinner.
  const kpis = resourcesResult.status === "ready" ? kpiSummary(resourcesResult.data) : undefined;
  const showKpiColumn = kpis === undefined || kpis.hasCasualties || kpis.formationGroups.length > 0;

  return (
    <BabsIconProvider lang={i18n.resolvedLanguage ?? i18n.language}>
      {messagesResult.status === "ready" && resourcesResult.status === "ready" && <DashboardTour />}
      <div className="flex flex-1 flex-col pt-[3.5rem] pr-3 pb-3 xl:min-h-0">
        <PageTitle className="mb-0 shrink-0 pl-3">{title}</PageTitle>
        <div
          className={clsx(
            "grid gap-1 xl:min-h-0 xl:flex-1",
            showKpiColumn
              ? "xl:grid-cols-[28rem_minmax(0,1fr)_18rem]"
              : "xl:grid-cols-[28rem_minmax(0,1fr)]",
          )}
        >
          {/* Message stack — last on mobile, first column on desktop */}
          <div className="order-3 flex min-h-0 flex-col xl:order-1" data-tour="dashboard-messages">
            {messagesResult.status === "loading" ? (
              <Spinner />
            ) : messagesResult.status === "error" ? (
              <Notification variant="danger">
                {t(`errors.${messagesResult.error.code}`)}
              </Notification>
            ) : (
              <PriorityMessageStack
                messages={stackMessages}
                selectedMessageId={effectiveSelectedId}
                onSelect={handleSelect}
                focusMessageIds={featureMessageIds}
                onClearFocus={clearFocus}
              />
            )}
          </div>
          {/* Map — second on mobile, middle column on desktop */}
          <section className="order-2 flex min-h-[24rem] min-w-0 flex-col gap-3 xl:order-2 xl:min-h-0 xl:pt-[28px]">
            {selectedMessage && (
              <div className="max-h-[38vh] shrink-0 overflow-y-auto rounded bg-bg-elevated">
                <JournalMessage
                  id={selectedMessage.id}
                  incidentId={incidentId}
                  message={selectedMessage}
                  divisions={selectedMessage.divisions.map((entry) => entry.division)}
                  showControls={false}
                  stabilizeActionBar
                />
              </div>
            )}
            <div
              className="min-h-[18rem] flex-1 overflow-hidden rounded border border-border bg-bg-elevated"
              data-tour="dashboard-map"
            >
              <IncidentMap
                embedded
                readOnly
                asOf={asOf}
                onFeatureSelect={selectFeature}
                deselectToken={deselectToken}
              />
            </div>
            <div data-tour="dashboard-timeline">
              <TimelineSlider
                framed={false}
                asOf={asOf}
                onAsOfChange={setAsOf}
                start={timelineStart}
                tickTimes={tickTimes}
              />
            </div>
          </section>
          {/* KPIs — first on mobile, last column on desktop */}
          {showKpiColumn && (
            <div className="order-1 xl:order-3 xl:pt-[28px]" data-tour="dashboard-figures">
              <DashboardKpis resourcesResult={resourcesResult} iconsLoaded={iconsLoaded} />
            </div>
          )}
        </div>
      </div>
    </BabsIconProvider>
  );
}
