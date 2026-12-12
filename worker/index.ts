import { Container } from "@cloudflare/containers";
import type { DurableObjectState } from "@cloudflare/workers-types";

interface Env {
  API_CONTAINER: {
    getByName(name: string): {
      fetch(request: Request): Promise<Response>;
    };
  };
  FRONTEND_URL: string;
  JWT_SECRET: string;
  MONGO_DB: string;
  MONGO_URI: string;
  SMTP_FROM?: string;
  SMTP_HOST?: string;
  SMTP_PASS?: string;
  SMTP_PORT?: string;
  SMTP_USER?: string;
}

export class BackendContainer extends Container<Env> {
  defaultPort = 8080;
  enableInternet = true;
  pingEndpoint = "container/health";
  sleepAfter = "2m";

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    this.envVars = {
      PORT: "8080",
      FRONTEND_URL: env.FRONTEND_URL,
      JWT_SECRET: env.JWT_SECRET,
      MONGO_DB: env.MONGO_DB,
      MONGO_URI: env.MONGO_URI,
      SMTP_FROM: env.SMTP_FROM ?? "noreply@NousAgent.com",
      SMTP_HOST: env.SMTP_HOST ?? "smtp.gmail.com",
      SMTP_PASS: env.SMTP_PASS ?? "",
      SMTP_PORT: env.SMTP_PORT ?? "587",
      SMTP_USER: env.SMTP_USER ?? "",
    };
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    if (!env.FRONTEND_URL || !env.JWT_SECRET || !env.MONGO_URI) {
      return new Response("Required Worker bindings are not configured", {
        status: 500,
      });
    }

    const container = env.API_CONTAINER.getByName("nousagent-api");
    return container.fetch(request);
  },
};
