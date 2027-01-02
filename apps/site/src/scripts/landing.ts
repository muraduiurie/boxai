// Behaviour for the prelaunch landing page: the opening-alert form, anonymous
// view counting, the bottom action bar and the language switch.
import { createApiClient } from "@sparmetric/api-client";

type Locale = "ro" | "ru";

const api = createApiClient();
const DRAFT_KEYS = { phone: "legio.phoneDraft", email: "legio.emailDraft" } as const;
const CHANNEL_KEY = "legio.channel";
const VIEW_KEY = "legio.viewCounted";

/** Acquisition source from the URL. The server reduces it to a safe label. */
function acquisitionSource(): string | undefined {
  const value = new URLSearchParams(location.search).get("utm_source");
  return value ? value.slice(0, 64) : undefined;
}

function storageGet(key: string): string | null {
  try {
    return sessionStorage.getItem(key);
  } catch {
    return null;
  }
}

function storageSet(key: string, value: string | null): void {
  try {
    if (value === null) sessionStorage.removeItem(key);
    else sessionStorage.setItem(key, value);
  } catch {
    // Private mode or storage disabled: the page works without it.
  }
}

type Channel = "phone" | "email";

/** Cheap client checks; the server is the authority on validity. */
function looksLikePhone(value: string): boolean {
  const digits = value.replace(/\D/g, "");
  return digits.length >= 8 && digits.length <= 15 && /^[+\d\s().-]+$/.test(value.trim());
}

/** One @, no spaces, a dotted domain ending in at least two letters. */
function looksLikeEmail(value: string): boolean {
  return value.length <= 254 && /^[^\s@]+@[^\s@.]+(\.[^\s@.]+)*\.[^\s@.\d]{2,}$/.test(value);
}

interface ChannelField {
  box: HTMLElement;
  input: HTMLInputElement;
  error: HTMLElement;
  describedBy: string;
  looksValid: (value: string) => boolean;
}

function initForm(): void {
  const form = document.querySelector<HTMLFormElement>("#alert-form");
  const status = document.querySelector<HTMLElement>("#alert-status");
  const button = form?.querySelector<HTMLButtonElement>("button[type=submit]");
  if (!form || !status || !button) return;

  const field = (channel: Channel, looksValid: ChannelField["looksValid"]): ChannelField | null => {
    const box = form.querySelector<HTMLElement>(`.field[data-channel="${channel}"]`);
    const input = form.querySelector<HTMLInputElement>(`#${channel}`);
    const error = form.querySelector<HTMLElement>(`#${channel}-error`);
    if (!box || !input || !error) return null;
    return { box, input, error, describedBy: input.getAttribute("aria-describedby") ?? "", looksValid };
  };
  const phoneField = field("phone", looksLikePhone);
  const emailField = field("email", looksLikeEmail);
  if (!phoneField || !emailField) return;
  const fields: Record<Channel, ChannelField> = { phone: phoneField, email: emailField };
  const radios = form.querySelectorAll<HTMLInputElement>('input[name="channel"]');

  const msg = form.dataset;
  let sending = false;
  let channel: Channel = "phone";

  function clearFieldError(f: ChannelField): void {
    f.input.removeAttribute("aria-invalid");
    f.input.setAttribute("aria-describedby", f.describedBy);
    f.error.hidden = true;
    f.error.textContent = "";
  }

  function showFieldError(f: ChannelField): void {
    f.error.textContent = f.box.dataset.msgInvalid ?? "";
    f.error.hidden = false;
    f.input.setAttribute("aria-invalid", "true");
    f.input.setAttribute("aria-describedby", `${f.error.id} ${f.describedBy}`.trim());
    f.input.focus();
  }

  function showStatus(kind: "saved" | "error" | "", text: string): void {
    status!.dataset.kind = kind;
    status!.textContent = text;
  }

  /** Shows one field; the hidden one keeps its text but is never sent. */
  function setChannel(next: Channel): void {
    channel = next;
    for (const name of ["phone", "email"] as const) {
      fields[name].box.hidden = name !== next;
      clearFieldError(fields[name]);
    }
    radios.forEach((radio) => (radio.checked = radio.value === next));
    showStatus("", "");
    storageSet(CHANNEL_KEY, next);
  }

  // Keep what the visitor typed, and their choice, across a language switch.
  for (const name of ["phone", "email"] as const) {
    const f = fields[name];
    const draft = storageGet(DRAFT_KEYS[name]);
    if (draft) f.input.value = draft;
    f.input.addEventListener("input", () => {
      storageSet(DRAFT_KEYS[name], f.input.value);
      if (f.input.getAttribute("aria-invalid") === "true") clearFieldError(f);
    });
  }
  if (storageGet(CHANNEL_KEY) === "email") setChannel("email");
  radios.forEach((radio) =>
    radio.addEventListener("change", () => {
      if (radio.checked) setChannel(radio.value === "email" ? "email" : "phone");
    }),
  );

  function setSending(on: boolean): void {
    sending = on;
    // aria-disabled, not disabled: the button keeps focus and stays announced.
    button!.setAttribute("aria-disabled", String(on));
    button!.textContent = on ? (msg.labelSending ?? "") : (msg.labelSubmit ?? "");
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (sending) return; // blocks double taps and repeat sends

    const f = fields[channel];
    const text = f.box.dataset;
    clearFieldError(f);
    showStatus("", "");
    const value = f.input.value.trim();
    if (!f.looksValid(value)) {
      showFieldError(f);
      return;
    }

    setSending(true);
    try {
      const { data, response } = await api.POST("/opening-alerts", {
        body: { [channel]: value, locale: form.dataset.locale as Locale, source: acquisitionSource() },
      });
      // Success is declared only on a confirmed save, never on the click.
      if (data?.status === "registered") {
        storageSet(DRAFT_KEYS.phone, null);
        storageSet(DRAFT_KEYS.email, null);
        storageSet(CHANNEL_KEY, null);
        form.hidden = true;
        showStatus("saved", text.msgSaved ?? "");
        status.focus();
      } else if (response.status === 422) {
        showFieldError(f);
      } else if (response.status === 429) {
        showStatus("error", msg.msgRateLimited ?? "");
      } else {
        showStatus("error", text.msgFailed ?? "");
      }
    } catch {
      showStatus("error", text.msgFailed ?? "");
    } finally {
      setSending(false);
    }
  });
}

/** In-page actions jump to the form and move focus to its heading. */
function initFormLinks(): void {
  const heading = document.querySelector<HTMLElement>("#anunt-title");
  if (!heading) return;
  document.querySelectorAll<HTMLAnchorElement>("a[data-form-link]").forEach((link) => {
    if (link.hash !== "#anunt" || link.pathname !== location.pathname) return;
    link.addEventListener("click", (event) => {
      event.preventDefault();
      const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
      heading.focus({ preventScroll: true });
      document.querySelector("#anunt")?.scrollIntoView({ behavior: reduce ? "auto" : "smooth", block: "start" });
      history.replaceState(null, "", "#anunt");
    });
  });
}

/**
 * Bottom action bar: shown only after the hero button has scrolled away, and
 * hidden while the form is on screen or a field has focus (so the keyboard and
 * the focused control are never covered).
 */
function initStickyAction(): void {
  const bar = document.querySelector<HTMLElement>("#sticky-action");
  const heroCta = document.querySelector<HTMLElement>("#hero-cta");
  const formSection = document.querySelector<HTMLElement>("#anunt");
  if (!bar || !heroCta || !formSection || !("IntersectionObserver" in window)) return;

  let heroGone = false;
  let formVisible = false;
  let fieldFocused = false;

  const update = () => {
    const show = heroGone && !formVisible && !fieldFocused;
    bar.hidden = !show;
    document.body.classList.toggle("has-sticky-action", show);
  };

  new IntersectionObserver(([entry]) => {
    if (!entry) return;
    // Gone means scrolled above the viewport, not merely below the fold.
    heroGone = !entry.isIntersecting && entry.boundingClientRect.bottom < 0;
    update();
  }).observe(heroCta);

  new IntersectionObserver(([entry]) => {
    if (!entry) return;
    formVisible = entry.isIntersecting;
    update();
  }).observe(formSection);

  document.addEventListener("focusin", (event) => {
    fieldFocused = event.target instanceof HTMLInputElement;
    update();
  });
  document.addEventListener("focusout", () => {
    fieldFocused = false;
    update();
  });
}

/** One anonymous view per browser session. Failures are ignored. */
function countView(): void {
  const form = document.querySelector<HTMLFormElement>("#alert-form");
  if (!form || storageGet(VIEW_KEY)) return;
  storageSet(VIEW_KEY, "1");
  api
    .POST("/landing-events", {
      body: {
        event: "landing_view",
        locale: form.dataset.locale as Locale,
        release: form.dataset.release as "prelaunch" | "live",
        source: acquisitionSource(),
      },
      keepalive: true,
    })
    .catch(() => undefined);
}

/**
 * Hero background video. Loaded only when the visitor has not asked for
 * reduced motion or reduced data; otherwise the poster image stays. A pause
 * control is always offered while it plays.
 */
function initHeroVideo(): void {
  const video = document.querySelector<HTMLVideoElement>("#hero-video");
  const toggle = document.querySelector<HTMLButtonElement>("#hero-video-toggle");
  if (!video || !toggle) return;

  const reduceMotion = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const saveData = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData === true;
  if (reduceMotion || saveData) return;

  for (const [type, src] of [
    ["video/webm", video.dataset.srcWebm],
    ["video/mp4", video.dataset.srcMp4],
  ] as const) {
    if (!src) continue;
    const source = document.createElement("source");
    source.type = type;
    source.src = src;
    video.append(source);
  }

  const label = toggle.querySelector<HTMLElement>(".visually-hidden");
  const sync = () => {
    const paused = video.paused;
    toggle.setAttribute("aria-pressed", String(paused));
    toggle.dataset.state = paused ? "paused" : "playing";
    if (label) label.textContent = (paused ? toggle.dataset.labelPlay : toggle.dataset.labelPause) ?? "";
  };
  video.addEventListener("play", sync);
  video.addEventListener("pause", sync);
  video.addEventListener("playing", () => {
    video.classList.add("is-playing");
    toggle.hidden = false;
  });
  toggle.addEventListener("click", () => {
    if (video.paused) void video.play();
    else video.pause();
  });

  video.load();
  // Autoplay can be refused (e.g. low power mode); the poster then stays.
  video.play().catch(() => undefined);
}

initForm();
initHeroVideo();
initFormLinks();
initStickyAction();
countView();
