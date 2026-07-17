import type { Bot } from "grammy";

export function registerStartHandler(bot: Bot): void {
  bot.command("start", async (ctx) => {
    await ctx.reply("PhotoBattle bot is ready.");
  });
}
