import { afterEach, expect, test, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { I18nContext } from "@/lib/i18n";
import catalog from "../../../internal/i18n/locales/en.json";
import { CodeRulesEditor } from "./code-rules";
import { ToastProvider } from "./common";

const saved = {
  revision: 2,
  keywords: ["magic number"],
  senders: [{ sender: "spam.test", action: "ignore" }],
};

function mount(
  handle: (path: string, method: string, body: unknown) => [unknown, number?],
) {
  const fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const [data, status = 200] = handle(
      String(input).replace(/^.*\/api\/v1/, ""),
      init?.method ?? "GET",
      init?.body ? JSON.parse(String(init.body)) : undefined,
    );
    return new Response(JSON.stringify(data), { status });
  });
  vi.stubGlobal("fetch", fetch);
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <I18nContext.Provider
        value={{ language: "en", catalog, setLanguage: () => {} }}
      >
        <ToastProvider>
          <CodeRulesEditor />
        </ToastProvider>
      </I18nContext.Provider>
    </QueryClientProvider>,
  );
}
const type = (label: string, value: string, index = 0) =>
  fireEvent.change(screen.getAllByLabelText(label)[index], {
    target: { value },
  });
const click = (name: string) =>
  fireEvent.click(screen.getByRole("button", { name }));

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

test("saves keywords and sender rules against the loaded revision", async () => {
  const updates: unknown[] = [];
  mount((_, method, body) => {
    if (method === "PUT") {
      updates.push(body);
      return [{ ...(body as object), revision: 3 }];
    }
    return [saved];
  });
  await screen.findByDisplayValue("magic number");
  type("Extra keywords", "magic number\n\nsecret word\n");
  click("Add sender rule");
  click("Save changes");
  await screen.findByText(catalog.code_rule_sender_invalid);
  expect(updates).toHaveLength(0);

  type("Sender address or domain", "shop.test", 1);
  type("Code format", "alphanumeric", 1);
  type("Length", "8");
  click("Save changes");
  await waitFor(() => expect(updates).toHaveLength(1));
  expect(updates[0]).toEqual({
    revision: 2,
    keywords: ["magic number", "secret word"],
    senders: [
      { sender: "spam.test", action: "ignore" },
      {
        sender: "shop.test",
        action: "detect",
        format: "alphanumeric",
        length: 8,
      },
    ],
  });
  await screen.findByText("Changes saved.");
  click("Save changes");
  await waitFor(() => expect(updates).toHaveLength(2));
  expect(updates[1]).toMatchObject({ revision: 3 });
});

test("tests the unsaved draft and drops the result once the draft changes", async () => {
  const tested: unknown[] = [];
  mount((path, _, body) => {
    if (path === "/settings/code-rules") return [saved];
    tested.push(body);
    return [{ code: "482913", reason: "keyword" }];
  });
  await screen.findByDisplayValue("magic number");
  type("Extra keywords", "draft word");
  type("Email text", "draft word 482913");
  click("Test");
  await screen.findByText("482913");
  expect(tested).toEqual([
    {
      keywords: ["draft word"],
      senders: saved.senders,
      sender: "",
      subject: "",
      text: "draft word 482913",
    },
  ]);
  type("Extra keywords", "other");
  await waitFor(() => expect(screen.queryByText("482913")).toBeNull());
});

test("a conflict keeps the draft until the saved rules are reloaded", async () => {
  let current = saved;
  mount((_, method) => {
    if (method !== "PUT") return [current];
    current = { ...saved, revision: 5, keywords: ["from elsewhere"] };
    return [
      { error: { code: "settings_conflict", message: "Settings changed" } },
      409,
    ];
  });
  await screen.findByDisplayValue("magic number");
  type("Extra keywords", "my draft");
  click("Save changes");
  await screen.findByText("Settings changed");
  expect(screen.getByDisplayValue("my draft")).toBeTruthy();
  click("Reload");
  await screen.findByDisplayValue("from elsewhere");
});
