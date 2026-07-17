import type { Bot } from "grammy";
import { registerPingHandler } from "./ping";
import { registerStartHandler } from "./start";

export function registerHandlers(bot: Bot): void {
  registerStartHandler(bot);
  registerPingHandler(bot);
}
