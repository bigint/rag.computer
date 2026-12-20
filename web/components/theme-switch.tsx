import { cx } from "@/lib/cx";
import { type Theme, usePrefs } from "@/lib/prefs";
import { Icon, type IconName } from "./icon";
import { Segmented, segment } from "./ui/segmented";

const OPTIONS: { name: string; value: Theme; icon: IconName }[] = [
  { name: "System", value: null, icon: "system" },
  { name: "Light", value: "light", icon: "light" },
  { name: "Dark", value: "dark", icon: "dark" }
];

export const ThemeSwitch = () => {
  const theme = usePrefs((p) => p.theme);
  const setPref = usePrefs((p) => p.setPref);

  return (
    <Segmented className="w-full" role="group" aria-label="Theme">
      {OPTIONS.map((option) => (
        <button
          key={option.name}
          type="button"
          onClick={() => setPref("theme", option.value)}
          aria-pressed={theme === option.value}
          className={cx(segment, "flex-1")}
        >
          <Icon name={option.icon} />
          {option.name}
        </button>
      ))}
    </Segmented>
  );
};
