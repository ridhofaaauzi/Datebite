import { describe, expect, it } from "vitest";
import { getPasswordStrength } from "./password-utils";

describe("getPasswordStrength", () => {
  it("returns level 0 for empty password", () => {
    expect(getPasswordStrength("").level).toBe(0);
  });

  it("classifies short lowercase password as Lemah", () => {
    const res = getPasswordStrength("abcdef");
    expect(res.level).toBe(1);
    expect(res.label).toBe("Lemah");
  });

  it("classifies 8+ char mixed-case password as Sedang", () => {
    const res = getPasswordStrength("DateBite");
    expect(res.level).toBe(2);
    expect(res.label).toBe("Sedang");
  });

  it("classifies 8+ char mixed-case with digits/symbols as Kuat", () => {
    const res = getPasswordStrength("DateBite2026!");
    expect(res.level).toBe(3);
    expect(res.label).toBe("Kuat");
  });
});
