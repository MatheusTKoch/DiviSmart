import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { changelog } from "../../src/data/changelog";
import { APP_VERSION } from "../../src/version";

describe("changelog e versão", () => {
  it("usa a mesma versão SemVer no app e no package.json", () => {
    const packageJson = JSON.parse(readFileSync("package.json", "utf8")) as {
      version: string;
    };
    expect(APP_VERSION).toBe("2.1.0");
    expect(packageJson.version).toBe(APP_VERSION);
  });

  it("lista a versão atual no topo do changelog", () => {
    expect(changelog[0]?.version).toBe(APP_VERSION);
    expect(changelog.map((release) => release.version)).toEqual([
      "2.1.0",
      "2.0.0",
      "1.0.0",
    ]);
  });

  it("separa a 2.0.0 por data", () => {
    const release = changelog.find((entry) => entry.version === "2.0.0");
    expect(release?.days?.length).toBeGreaterThan(0);
    expect(release?.days?.[0]?.date).toBe("10/01/2026");
    expect(release?.days?.at(-1)?.date).toBe("25/12/2026");
  });
});
