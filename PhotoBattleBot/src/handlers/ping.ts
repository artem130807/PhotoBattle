import type { Bot } from "grammy";

export function registerPingHandler(bot: Bot): void {
  bot.command("ping", async (ctx) => {
    await ctx.reply("pong");
  });
}
