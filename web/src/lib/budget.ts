// How a viewing budget reads to people. One place, so the player's refusal
// and the account page say the same thing.
import type { BudgetStatus } from "./api/client";

const whenFmt = (d: Date): string => {
  const time = d.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
  return d.toDateString() === new Date().toDateString() ? time : `${d.toLocaleDateString([], { weekday: "short" })} ${time}`;
};

const hours = (h: number): string => (h % 24 === 0 && h > 24 ? `${h / 24} days` : h === 24 ? "day" : `${h} hours`);

/** "3 h 20 min", from minutes. */
export const minutesText = (m: number): string => (m >= 60 ? `${Math.floor(m / 60)} h${m % 60 ? ` ${m % 60} min` : ""}` : `${m} min`);

/** The refusal shown when nothing new may start. */
export const spentMessage = (st: BudgetStatus): string =>
  st.nextAt ? `Viewing time used up. More opens at ${whenFmt(new Date(st.nextAt))}.` : "Viewing time used up.";

/** The allowance in one line, or null when the account has no limit. */
export const allowanceText = (st: BudgetStatus): string | null =>
  !st.limited || st.maxMinutes === undefined || st.leftMinutes === undefined || st.windowHours === undefined
    ? null
    : st.leftMinutes > 0
      ? `${minutesText(st.leftMinutes)} left of ${minutesText(st.maxMinutes)} per ${hours(st.windowHours)}`
      : spentMessage(st);
