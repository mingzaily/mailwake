import { useI18n } from "@/lib/i18n";
import { PageHeading, Panel } from "@/components/common";
import { DeliveryEditor } from "@/components/delivery-form";
import { CodeRulesEditor } from "@/components/code-rules";
export function Notifications() {
  const { t } = useI18n();
  return (
    <div className="mx-auto flex w-full max-w-[960px] flex-col gap-5">
      <PageHeading
        title={t("ui.notifications")}
        description={t("ui.notifications_description")}
      />
      <Panel>
        <div className="p-4 md:p-5">
          <DeliveryEditor />
        </div>
      </Panel>
      <Panel title={t("ui.code_rules")}>
        <div className="flex flex-col gap-5 p-4 md:p-5">
          <p className="text-sm text-muted-foreground">
            {t("ui.code_rules_description")}
          </p>
          <CodeRulesEditor />
        </div>
      </Panel>
    </div>
  );
}
