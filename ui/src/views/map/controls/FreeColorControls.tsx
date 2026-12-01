import { clsx } from "clsx";
import { AREA_FILL_OPACITY, FREE_COLORS } from "components/babs/lineAndZoneTypes";
import { useTranslation } from "react-i18next";

/** A colour as "#rrggbb" with an opacity, as "#rrggbbaa". */
const withOpacity = (color: string, opacity: number): string =>
  `${color}${Math.round(opacity * 255)
    .toString(16)
    .padStart(2, "0")}`;

interface FreeColorControlsProps {
  /** An area also chooses between a filled and an outline-only variant of each colour. */
  area: boolean;
  /** The colour the feature has of its own, if any (a typed feature has none). */
  color: string | undefined;
  /** Whether the area is left unfilled. */
  noFill: boolean;
  onChoose: (color: string, noFill: boolean) => void;
  /** Without the small heading, where the panel already says "own colour". */
  withoutTitle?: boolean;
}

/**
 * A short choice of colours for a line or an area that is none of the types, kept quieter than the
 * types: a small heading and round swatches. For an area each colour comes twice, with the fill
 * and as an outline only, so one tap chooses both.
 */
export function FreeColorControls({
  area,
  color,
  noFill,
  onChoose,
  withoutTitle,
}: FreeColorControlsProps) {
  const { t } = useTranslation();

  const row = (outline: boolean, caption?: string) => (
    <fieldset className="flex min-w-0 items-center gap-2" aria-label={caption}>
      {caption && <span className="w-20 shrink-0 text-[11px] text-gray-500">{caption}</span>}
      <div className="flex gap-1.5">
        {FREE_COLORS.map(({ key, color: value }) => {
          const name = t(`mapview.freeColor.colors.${key}`);
          const selected = color === value && noFill === outline;

          return (
            <button
              key={key}
              type="button"
              aria-pressed={selected}
              aria-label={caption ? `${name}, ${caption}` : name}
              title={name}
              className={clsx(
                "h-6 w-6 rounded-full border-2",
                selected && "ring-2 ring-primary ring-offset-1",
              )}
              style={{
                borderColor: value,
                // the fill is the colour, more transparent; an outline-only swatch has none
                backgroundColor: outline
                  ? "transparent"
                  : area
                    ? withOpacity(value, AREA_FILL_OPACITY)
                    : value,
              }}
              onClick={() => onChoose(value, outline)}
            />
          );
        })}
      </div>
    </fieldset>
  );

  return (
    <div className="flex flex-col gap-1.5" data-testid="free-color">
      {!withoutTitle && (
        <span className="text-[11px] font-semibold text-gray-500">
          {t("mapview.freeColor.title")}
        </span>
      )}
      {area ? (
        <>
          {row(false, t("mapview.freeColor.filled"))}
          {row(true, t("mapview.freeColor.outline"))}
        </>
      ) : (
        row(false)
      )}
    </div>
  );
}
