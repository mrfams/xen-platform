import { test } from "node:test";
import assert from "node:assert/strict";
import {
  providerOf,
  providerEnvName,
  hasKeyFor,
  configuredProviders,
} from "./config.js";

test("providerOf splits model spec on colon", () => {
  assert.equal(providerOf("anthropic:claude-sonnet-4-6"), "anthropic");
  assert.equal(providerOf("openai:gpt-4"), "openai");
  assert.equal(providerOf("no-colon"), "no-colon");
  assert.equal(providerOf(""), "");
});

test("providerEnvName maps providers to env var names", () => {
  assert.equal(providerEnvName("anthropic"), "ANTHROPIC_API_KEY");
  assert.equal(providerEnvName("openai"), "OPENAI_API_KEY");
  assert.equal(providerEnvName("google-genai"), "GOOGLE_API_KEY");
  assert.equal(providerEnvName("deepseek"), "DEEPSEEK_API_KEY");
  assert.equal(providerEnvName("custom"), "CUSTOM_API_KEY");
});

test("hasKeyFor reflects process.env at call time", () => {
  delete process.env.ANTHROPIC_API_KEY;
  assert.equal(hasKeyFor("anthropic:claude"), false);
  process.env.ANTHROPIC_API_KEY = "sk-test";
  assert.equal(hasKeyFor("anthropic:claude"), true);
  delete process.env.ANTHROPIC_API_KEY;
});

test("configuredProviders lists only providers with keys", () => {
  delete process.env.ANTHROPIC_API_KEY;
  delete process.env.OPENAI_API_KEY;
  delete process.env.GOOGLE_API_KEY;
  delete process.env.DEEPSEEK_API_KEY;
  assert.deepEqual(configuredProviders(), []);
  process.env.OPENAI_API_KEY = "sk-openai";
  process.env.DEEPSEEK_API_KEY = "sk-deepseek";
  assert.deepEqual(configuredProviders(), ["openai", "deepseek"]);
  delete process.env.OPENAI_API_KEY;
  delete process.env.DEEPSEEK_API_KEY;
});