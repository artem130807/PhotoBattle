import { Bot } from "grammy";
import { env } from "../config/env";

export function createBot(): Bot {
  return new Bot(env.BOT_TOKEN);
}
