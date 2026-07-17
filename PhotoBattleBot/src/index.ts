import { createBot } from "./app/create-bot";
import { registerHandlers } from "./handlers";
import { logger } from "./shared/logger";

const bot = createBot();
registerHandlers(bot);

bot.start({
  onStart: ({ username }) => {
    logger.info(`Bot @${username} started`);
  }
});
