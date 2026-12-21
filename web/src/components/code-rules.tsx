import { useEffect, useState } from "react";
import { useFieldArray, useForm } from "react-hook-form";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Trash2 } from "lucide-react";
import { api } from "@/lib/api";
import { useI18n } from "@/lib/i18n";
import type { CodeMatch, CodeRules, CodeSenderRule } from "@/lib/types";
import {
  BusyButton,
  ErrorNotice,
  FormActions,
  LoadingState,
  Panel,
  SelectField,
  TextAreaField,
  TextField,
  useActionError,
  useToast,
} from "./common";
import { Button } from "./ui/button";
import {
  FieldDescription,
  FieldGroup,
  FieldLegend,
  FieldSet,
} from "./ui/field";

type SenderValues = {
  sender: string;
  kind: "digits" | "alphanumeric" | "ignore";
  length: number;
};
type RuleValues = { keywords: string; senders: SenderValues[] };
type MessageValues = { sender: string; subject: string; text: string };

// The column header names the fields when the form is wide; narrow rows show their own labels.
const senderColumns =
  "@2xl/field-group:grid-cols-[minmax(0,1fr)_12rem_6rem_2.25rem] @2xl/field-group:gap-3 @2xl/field-group:px-3";
const senderRow = `grid grid-cols-[minmax(0,1fr)_3.5rem_2.25rem] items-start gap-3 p-3 @2xl/field-group:py-2 ${senderColumns} @2xl/field-group:[&_[data-slot=field]>:first-child]:sr-only`;

const queryKey = ["code-rules"];
const senderPattern = /^\s*(?:[^\s@]*@)?[^\s@.]+(?:\.[^\s@.]+)+\s*$/;

function formValues(rules: CodeRules): RuleValues {
  return {
    keywords: rules.keywords.join("\n"),
    senders: rules.senders.map((rule) => ({
      sender: rule.sender,
      kind: rule.action === "ignore" ? "ignore" : (rule.format ?? "digits"),
      length: rule.length ?? 6,
    })),
  };
}

function rulesPayload(values: RuleValues) {
  return {
    keywords: values.keywords.split("\n").filter((line) => line.trim()),
    senders: values.senders.map(({ sender, kind, length }): CodeSenderRule =>
      kind === "ignore"
        ? { sender, action: "ignore" }
        : { sender, action: "detect", format: kind, length },
    ),
  };
}

export function CodeRulesEditor() {
  const { t } = useI18n();
  // An open form keeps its own draft, so each visit starts from freshly loaded rules.
  const query = useQuery({
    queryKey,
    queryFn: () => api<CodeRules>("/settings/code-rules"),
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  });
  if (!query.data)
    return (
      <Panel title={t("ui.code_rules")}>
        {query.isPending ? (
          <LoadingState />
        ) : (
          <div className="p-4 md:p-5">
            <ErrorNotice error={query.error} />
          </div>
        )}
      </Panel>
    );
  return (
    <CodeRulesForm
      initial={query.data}
      reload={async () => {
        const result = await query.refetch();
        if (result.error) throw result.error;
        return result.data!;
      }}
    />
  );
}

function CodeRulesForm({
  initial,
  reload,
}: {
  initial: CodeRules;
  reload: () => Promise<CodeRules>;
}) {
  const { t } = useI18n();
  const toast = useToast();
  const client = useQueryClient();
  const [error, setError] = useActionError();
  const [revision, setRevision] = useState(initial.revision);
  const {
    control,
    register,
    reset,
    watch,
    trigger,
    getValues,
    subscribe,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<RuleValues>({ defaultValues: formValues(initial) });
  const senders = useFieldArray({ control, name: "senders" });

  function accept(rules: CodeRules) {
    reset(formValues(rules));
    setRevision(rules.revision);
    setError(undefined);
  }
  async function reloadRules() {
    try {
      accept(await reload());
    } catch (error) {
      setError(error);
    }
  }
  async function save(values: RuleValues) {
    setError(undefined);
    try {
      const saved = await api<CodeRules>("/settings/code-rules", {
        method: "PUT",
        body: { revision, ...rulesPayload(values) },
      });
      client.setQueryData(queryKey, saved);
      accept(saved);
      toast(t("ui.saved"));
    } catch (error) {
      setError(error);
    }
  }
  return (
    <>
      <Panel title={t("ui.code_rules")}>
        <form
          className="flex flex-col gap-5 p-4 md:p-5"
          noValidate
          onSubmit={handleSubmit(save)}
        >
          <FieldSet disabled={isSubmitting} className="gap-5">
            <p className="text-sm text-pretty text-muted-foreground">
              {t("ui.code_rules_description")}
            </p>
            <ErrorNotice error={error} reload={() => void reloadRules()} />
            <FieldGroup>
              <TextAreaField
                label={t("ui.code_keywords")}
                hint={t("ui.code_keywords_hint")}
                autoComplete="off"
                spellCheck={false}
                rows={3}
                {...register("keywords")}
              />
              <FieldSet className="gap-3">
                <FieldLegend variant="label" className="mb-1">
                  {t("ui.code_senders")}
                </FieldLegend>
                <FieldDescription className="text-pretty">
                  {t("ui.code_senders_hint")}
                </FieldDescription>
                {senders.fields.length > 0 && (
                  <div className="divide-y divide-border-subtle rounded-md border border-border-subtle">
                    <div
                      aria-hidden="true"
                      className={`hidden bg-muted/50 py-2 text-xs font-medium text-muted-foreground @2xl/field-group:grid ${senderColumns}`}
                    >
                      <span>{t("ui.code_sender")}</span>
                      <span>{t("ui.code_kind")}</span>
                      <span>{t("ui.code_length")}</span>
                    </div>
                    {senders.fields.map((field, index) => {
                      const ignored =
                        watch(`senders.${index}.kind`) === "ignore";
                      return (
                        <div key={field.id} className={senderRow}>
                          <div className="col-span-2 @2xl/field-group:col-span-1">
                            <TextField
                              label={t("ui.code_sender")}
                              placeholder="example.com"
                              autoComplete="off"
                              autoCapitalize="none"
                              spellCheck={false}
                              error={errors.senders?.[index]?.sender?.message}
                              {...register(`senders.${index}.sender`, {
                                validate: (value) =>
                                  senderPattern.test(value) ||
                                  t("code_rule_sender_invalid"),
                              })}
                            />
                          </div>
                          <SelectField
                            label={t("ui.code_kind")}
                            fieldClassName={
                              ignored
                                ? "col-span-3 @2xl/field-group:col-span-1"
                                : undefined
                            }
                            {...register(`senders.${index}.kind`)}
                          >
                            <option value="digits">
                              {t("ui.code_kind_digits")}
                            </option>
                            <option value="alphanumeric">
                              {t("ui.code_kind_alphanumeric")}
                            </option>
                            <option value="ignore">
                              {t("ui.code_kind_ignore")}
                            </option>
                          </SelectField>
                          {!ignored && (
                            <div className="col-span-2 @2xl/field-group:col-span-1">
                              <TextField
                                label={t("ui.code_length")}
                                type="number"
                                min={4}
                                max={12}
                                error={errors.senders?.[index]?.length?.message}
                                {...register(`senders.${index}.length`, {
                                  valueAsNumber: true,
                                  validate: (value) =>
                                    (Number.isInteger(value) &&
                                      value >= 4 &&
                                      value <= 12) ||
                                    t("code_rule_shape_invalid"),
                                })}
                              />
                            </div>
                          )}
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="col-start-3 row-start-1 mt-8 text-muted-foreground @2xl/field-group:col-start-4 @2xl/field-group:mt-0"
                            title={t("ui.remove")}
                            aria-label={`${t("ui.remove")} ${watch(`senders.${index}.sender`)}`}
                            onClick={() => senders.remove(index)}
                          >
                            <Trash2 />
                          </Button>
                        </div>
                      );
                    })}
                  </div>
                )}
                <Button
                  type="button"
                  variant="outline"
                  className="self-start"
                  onClick={() =>
                    senders.append({ sender: "", kind: "digits", length: 6 })
                  }
                >
                  <Plus data-icon="inline-start" />
                  {t("ui.code_sender_add")}
                </Button>
              </FieldSet>
            </FieldGroup>
            <FormActions>
              <BusyButton type="submit" busy={isSubmitting}>
                {t("ui.save")}
              </BusyButton>
            </FormActions>
          </FieldSet>
        </form>
      </Panel>
      <CodeRulesTest
        draft={async () =>
          (await trigger(undefined, { shouldFocus: true }))
            ? rulesPayload(getValues())
            : undefined
        }
        onDraftChange={(changed) =>
          subscribe({ formState: { values: true }, callback: changed })
        }
      />
    </>
  );
}

function CodeRulesTest({
  draft,
  onDraftChange,
}: {
  draft: () => Promise<ReturnType<typeof rulesPayload> | undefined>;
  onDraftChange: (changed: () => void) => () => void;
}) {
  const { t } = useI18n();
  const [error, setError] = useActionError();
  const [match, setMatch] = useState<CodeMatch>();
  const {
    register,
    subscribe,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<MessageValues>({
    defaultValues: { sender: "", subject: "", text: "" },
  });
  // A result describes only the rules and message it was computed from.
  useEffect(() => {
    const clear = () => setMatch(undefined);
    const stops = [
      onDraftChange(clear),
      subscribe({ formState: { values: true }, callback: clear }),
    ];
    return () => stops.forEach((stop) => stop());
    // eslint-disable-next-line react-hooks/exhaustive-deps -- both subscriptions are stable per form
  }, []);
  async function run(message: MessageValues) {
    setError(undefined);
    setMatch(undefined);
    const rules = await draft();
    if (!rules) return;
    try {
      setMatch(
        await api<CodeMatch>("/settings/code-rules/test", {
          method: "POST",
          body: { ...rules, ...message },
        }),
      );
    } catch (error) {
      setError(error);
    }
  }
  return (
    <Panel title={t("ui.code_test")}>
      <form className="p-4 md:p-5" noValidate onSubmit={handleSubmit(run)}>
        <FieldSet disabled={isSubmitting} className="gap-4">
          <FieldDescription>{t("ui.code_test_hint")}</FieldDescription>
          <ErrorNotice error={error} />
          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <TextField
              label={t("ui.code_test_sender")}
              placeholder="login@example.com"
              autoComplete="off"
              autoCapitalize="none"
              spellCheck={false}
              {...register("sender")}
            />
            <TextField
              label={t("ui.subject")}
              autoComplete="off"
              {...register("subject")}
            />
          </div>
          <TextAreaField
            label={t("ui.code_test_text")}
            autoComplete="off"
            spellCheck={false}
            rows={4}
            className="max-h-60"
            {...register("text")}
          />
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div role="status" className="min-w-0">
              {match && (
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                  {match.code && (
                    <span className="rounded-md border px-3 py-1 font-mono text-lg font-semibold tracking-wider">
                      {match.code}
                    </span>
                  )}
                  <span className="text-sm text-muted-foreground">
                    {t(`ui.code_reason_${match.reason}`)}
                  </span>
                </div>
              )}
            </div>
            <BusyButton
              type="submit"
              variant="outline"
              className="ml-auto"
              busy={isSubmitting}
            >
              {t("ui.code_test_run")}
            </BusyButton>
          </div>
        </FieldSet>
      </form>
    </Panel>
  );
}
