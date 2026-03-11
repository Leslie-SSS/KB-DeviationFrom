import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import {
  formatPrice,
  formatVolume,
  formatPercent,
  formatTimeAgo,
} from "../format";

describe("formatPrice", () => {
  it("should format large prices (>= 1000) with toLocaleString", () => {
    expect(formatPrice(1500)).toBe("1,500.00");
    expect(formatPrice(1000)).toBe("1,000.00");
    expect(formatPrice(65000.123)).toBe("65,000.12");
  });

  it("should format medium prices (>= 1) with 4 decimals", () => {
    expect(formatPrice(1.5)).toBe("1.5000");
    expect(formatPrice(100)).toBe("100.0000");
    expect(formatPrice(999.9999)).toBe("999.9999");
  });

  it("should format small prices (< 1) with toPrecision", () => {
    expect(formatPrice(0.5)).toBe("0.5000");
    // toPrecision(4) returns decimal format, not scientific notation
    expect(formatPrice(0.00001234)).toBe("0.00001234");
  });

  it("should handle zero", () => {
    const result = formatPrice(0);
    // toPrecision(4) on 0 returns '0.000'
    expect(result).toBe("0.000");
  });
});

describe("formatVolume", () => {
  it("should format billions with B suffix", () => {
    expect(formatVolume(1.5e9)).toBe("1.50B");
    expect(formatVolume(2e9)).toBe("2.00B");
  });

  it("should format millions with M suffix", () => {
    expect(formatVolume(1.5e6)).toBe("1.50M");
    expect(formatVolume(999999999)).toBe("1000.00M");
  });

  it("should format thousands with K suffix", () => {
    expect(formatVolume(1500)).toBe("1.50K");
    expect(formatVolume(999999)).toBe("1000.00K");
  });

  it("should format small volumes with 2 decimals", () => {
    expect(formatVolume(500)).toBe("500.00");
    expect(formatVolume(999)).toBe("999.00");
  });
});

describe("formatPercent", () => {
  it("should format positive values with + sign", () => {
    expect(formatPercent(5.5)).toBe("+5.50%");
    expect(formatPercent(0.1)).toBe("+0.10%");
  });

  it("should format negative values with - sign", () => {
    expect(formatPercent(-5.5)).toBe("-5.50%");
    expect(formatPercent(-0.1)).toBe("-0.10%");
  });

  it("should format zero with + sign", () => {
    expect(formatPercent(0)).toBe("+0.00%");
  });
});

describe("formatTimeAgo", () => {
  // Mock translation function
  const mockT = vi.fn((key: string, options?: { count?: number }) => {
    const translations: Record<string, string> = {
      "time.justNow": "Just now",
      "time.minutesAgo": `${options?.count ?? 0} minutes ago`,
      "time.hoursAgo": `${options?.count ?? 0} hours ago`,
      "time.daysAgo": `${options?.count ?? 0} days ago`,
    };
    return translations[key] || key;
  });

  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2024-01-15T12:00:00Z"));
    mockT.mockClear();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('should return "Just now" for less than 1 minute', () => {
    const date = new Date("2024-01-15T11:59:30Z");
    expect(formatTimeAgo(date, mockT)).toBe("Just now");
    expect(mockT).toHaveBeenCalledWith("time.justNow");
  });

  it("should return minutes ago for less than 1 hour", () => {
    const date = new Date("2024-01-15T11:30:00Z");
    expect(formatTimeAgo(date, mockT)).toBe("30 minutes ago");
    expect(mockT).toHaveBeenCalledWith("time.minutesAgo", { count: 30 });
  });

  it("should return hours ago for less than 24 hours", () => {
    const date = new Date("2024-01-15T06:00:00Z");
    expect(formatTimeAgo(date, mockT)).toBe("6 hours ago");
    expect(mockT).toHaveBeenCalledWith("time.hoursAgo", { count: 6 });
  });

  it("should return days ago for more than 24 hours", () => {
    const date = new Date("2024-01-12T12:00:00Z");
    expect(formatTimeAgo(date, mockT)).toBe("3 days ago");
    expect(mockT).toHaveBeenCalledWith("time.daysAgo", { count: 3 });
  });

  it("should accept string date", () => {
    const dateStr = "2024-01-15T11:59:00Z";
    expect(formatTimeAgo(dateStr, mockT)).toBe("1 minutes ago");
    expect(mockT).toHaveBeenCalledWith("time.minutesAgo", { count: 1 });
  });
});
