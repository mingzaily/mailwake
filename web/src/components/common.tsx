import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
  type ComponentProps,
  type CSSProperties,
  type ReactNode,
} from "react";
import { toast } from "sonner";
import { Toaster, ToastMessage } from "./ui/sonner";
import { APIError } from "@/lib/api";
import { useI18n } from "@/lib/i18n";
import { Card, CardHeader, CardTitle, CardAction } from "./ui/card";
import { Separator } from "./ui/separator";
import { Button } from "./ui/button";
import { NativeSelect } from "./ui/native-select";
import { Spinner } from "./ui/spinner";
import { Input } from "./ui/input";
import { Textarea } from "./ui/textarea";
import { Alert, AlertDescription } from "./ui/alert";
import { Field, FieldDescription, FieldError, FieldLabel } from "./ui/field";
import { Empty, EmptyHeader, EmptyDescription } from "./ui/empty";

export function LoadingState() {
  const { t } = useI18n();
  return (
    <p className="px-4 py-3 text-muted-foreground" role="status">
      {t("ui.loading")}
    </p>
  );
}

export function Panel({
  title,
  actions,
  children,
}: {
  title?: ReactNode;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <Card className="min-w-0 gap-0 overflow-hidden py-0">
      {(title || actions) && (
        <>
          <CardHeader className="flex flex-row items-center gap-3 px-4 py-3">
            {title && (
              <CardTitle className="text-sm">
                <h2>{title}</h2>
              </CardTitle>
            )}
            {actions && (
              <CardAction className="ml-auto flex flex-wrap items-center gap-2 self-center">
                {actions}
              </CardAction>
            )}
          </CardHeader>
          <Separator className="bg-border-subtle" />
        </>
      )}
      {children}
    </Card>
  );
}
export function PageHeading({
  title,
  description,
  actions,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
}) {
  return (
    <header className="flex flex-wrap items-end gap-4">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        {description && (
          <p className="mt-1 text-muted-foreground">{description}</p>
        )}
      </div>
      {actions && (
        <div className="flex flex-wrap items-center gap-2 md:ml-auto">
          {actions}
        </div>
      )}
    </header>
  );
}
export function TextField({
  label,
  error,
  hint,
  ...props
}: ComponentProps<typeof Input> & {
  label: string;
  error?: string;
  hint?: string;
}) {
  const id = useId();
  return (
    <Field data-invalid={!!error}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Input
        id={id}
        aria-invalid={!!error}
        aria-describedby={
          error ? `${id}-error` : hint ? `${id}-hint` : undefined
        }
        {...props}
      />
      {hint && <FieldDescription id={`${id}-hint`}>{hint}</FieldDescription>}
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </Field>
  );
}
export function TextAreaField({
  label,
  hint,
  ...props
}: ComponentProps<typeof Textarea> & { label: string; hint?: string }) {
  const id = useId();
  return (
    <Field>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <Textarea
        id={id}
        aria-describedby={hint ? `${id}-hint` : undefined}
        {...props}
      />
      {hint && <FieldDescription id={`${id}-hint`}>{hint}</FieldDescription>}
    </Field>
  );
}
export function SelectField({
  label,
  children,
  fieldClassName,
  labelAction,
  ...props
}: ComponentProps<typeof NativeSelect> & {
  label: string;
  fieldClassName?: string;
  labelAction?: ReactNode;
}) {
  const id = useId();
  return (
    <Field className={fieldClassName}>
      <div className="flex items-center justify-between gap-3">
        <FieldLabel htmlFor={id}>{label}</FieldLabel>
        {labelAction}
      </div>
      <NativeSelect id={id} {...props}>
        {children}
      </NativeSelect>
    </Field>
  );
}
export function ErrorNotice({
  error,
  reload,
}: {
  error: unknown;
  reload?: () => void;
}) {
  const { t } = useI18n();
  if (!error) return null;
  return (
    <Alert variant="destructive" role="alert">
      <AlertDescription>
        <p>
          {error instanceof APIError &&
          error.failure.params?.reason !== "invalid_response"
            ? error.message
            : t("ui.core_unreachable")}
        </p>
        {error instanceof APIError && error.status === 429 && (
          <p>{t("ui.wait_seconds", { seconds: error.retryAfter })}</p>
        )}
        {error instanceof APIError && error.conflict && (
          <>
            <p>{t("ui.conflict")}</p>
            {reload && (
              <Button type="button" variant="outline" onClick={reload}>
                {t("ui.reload")}
              </Button>
            )}
          </>
        )}
      </AlertDescription>
    </Alert>
  );
}
export function BusyButton({
  busy,
  children,
  ...props
}: ComponentProps<typeof Button> & { busy: boolean }) {
  return (
    <Button {...props} disabled={busy || props.disabled} aria-busy={busy}>
      {busy && <Spinner data-icon="inline-start" />}
      {children}
    </Button>
  );
}
export function EmptyState({ message }: { message?: string }) {
  const { t } = useI18n();
  return (
    <Empty>
      <EmptyHeader>
        <EmptyDescription>{message ?? t("ui.empty")}</EmptyDescription>
      </EmptyHeader>
    </Empty>
  );
}
export function Time({ value }: { value?: string | null }) {
  const { language } = useI18n();
  if (value == null || value === "")
    return <span className="text-muted-foreground">—</span>;
  if (typeof value !== "string")
    throw new TypeError("Time requires an ISO timestamp string");
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return <span>—</span>;
  return (
    <time
      className="font-mono text-[13px] tabular-nums"
      dateTime={date.toISOString()}
      title={date.toLocaleString(language)}
    >
      {new Intl.DateTimeFormat(language, {
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
        hour12: false,
      }).format(date)}
    </time>
  );
}
type ToastKind = "success" | "error";
type Notify = (message: ReactNode, kind?: ToastKind) => void;
const ToastContext = createContext<Notify>(() => {});
export const useToast = () => useContext(ToastContext);
export function ToastProvider({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  const toasterId = useId();
  const notify = useCallback<Notify>(
    (message, kind = "success") => {
      const duration = kind === "error" ? 8000 : 4000;
      toast[kind](<ToastMessage duration={duration}>{message}</ToastMessage>, {
        toasterId,
        duration,
      });
    },
    [toasterId],
  );
  return (
    <ToastContext.Provider value={notify}>
      {children}
      <Toaster
        id={toasterId}
        containerAriaLabel={t("ui.operation_feedback")}
        position="top-right"
        richColors
        closeButton
        style={{ "--width": "300px" } as CSSProperties}
        offset={24}
        mobileOffset={16}
        toastOptions={{
          closeButtonAriaLabel: t("ui.close"),
          classNames: {
            toast: "mailwake-toast",
            closeButton: "mailwake-toast-close",
          },
        }}
      />
    </ToastContext.Provider>
  );
}

// Conflicts need a persistent reload action; other operation failures use a toast.
export function useActionError(): [unknown, (error: unknown) => void] {
  const [error, setError] = useState<unknown>();
  const toast = useToast();
  const { t } = useI18n();
  function report(value: unknown) {
    if (!value || (value instanceof APIError && value.conflict)) {
      setError(value);
      return;
    }
    setError(undefined);
    const message =
      value instanceof APIError &&
      value.failure.params?.reason !== "invalid_response"
        ? value.message
        : t("ui.core_unreachable");
    toast(
      <>
        <p>{message}</p>
        {value instanceof APIError && value.status === 429 && (
          <p>{t("ui.wait_seconds", { seconds: value.retryAfter })}</p>
        )}
      </>,
      "error",
    );
  }
  return [error, report];
}

export function FormActions({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center justify-end gap-3">
      {children}
    </div>
  );
}
export function InlineConfirm({
  label,
  question,
  confirm,
  onConfirm,
  busy,
}: {
  label: string;
  question: string;
  confirm: string;
  onConfirm: () => Promise<void>;
  busy: boolean;
}) {
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const wasOpen = useRef(false);
  const description = useId();
  useEffect(() => {
    if (open) cancel.current?.focus();
    else if (wasOpen.current) trigger.current?.focus();
    wasOpen.current = open;
  }, [open]);
  const { t } = useI18n();
  return open ? (
    <div className="flex flex-wrap items-center gap-2 whitespace-normal">
      <span id={description} className="max-w-90 text-muted-foreground">
        {question}
      </span>
      <BusyButton
        aria-describedby={description}
        variant="destructive"
        busy={busy}
        onClick={() => void onConfirm()}
      >
        {confirm}
      </BusyButton>
      <Button
        ref={cancel}
        aria-describedby={description}
        variant="ghost"
        disabled={busy}
        onClick={() => setOpen(false)}
      >
        {t("ui.cancel")}
      </Button>
    </div>
  ) : (
    <Button ref={trigger} variant="ghost" onClick={() => setOpen(true)}>
      {label}
    </Button>
  );
}
