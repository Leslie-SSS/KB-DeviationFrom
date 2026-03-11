import { describe, it, expect } from "vitest";
import {
  calculateZone,
  getZoneColor,
  getZoneLabelKey,
  getZoneDescKey,
  type SignalZone,
} from "../quadrant";

describe("calculateZone", () => {
  describe("GOLDEN_LONG", () => {
    it("should return GOLDEN_LONG when RSI < 30 and score > 80", () => {
      expect(calculateZone(25, 85)).toBe("GOLDEN_LONG");
      expect(calculateZone(29, 81)).toBe("GOLDEN_LONG");
      expect(calculateZone(10, 100)).toBe("GOLDEN_LONG");
    });

    it("should NOT return GOLDEN_LONG when RSI >= 30", () => {
      expect(calculateZone(30, 85)).not.toBe("GOLDEN_LONG");
      expect(calculateZone(35, 90)).not.toBe("GOLDEN_LONG");
    });

    it("should NOT return GOLDEN_LONG when score < 80", () => {
      expect(calculateZone(25, 79)).not.toBe("GOLDEN_LONG");
    });
  });

  describe("GOLDEN_SHORT", () => {
    it("should return GOLDEN_SHORT when RSI > 70 and score <= -80", () => {
      expect(calculateZone(75, -85)).toBe("GOLDEN_SHORT");
      expect(calculateZone(71, -81)).toBe("GOLDEN_SHORT");
      expect(calculateZone(90, -100)).toBe("GOLDEN_SHORT");
    });

    it("should NOT return GOLDEN_SHORT when RSI <= 70", () => {
      expect(calculateZone(70, -85)).not.toBe("GOLDEN_SHORT");
      expect(calculateZone(65, -90)).not.toBe("GOLDEN_SHORT");
    });

    it("should NOT return GOLDEN_SHORT when score > -80", () => {
      expect(calculateZone(75, -79)).not.toBe("GOLDEN_SHORT");
    });
  });

  describe("WATCH_LONG", () => {
    it("should return WATCH_LONG when RSI < 40 and score >= 50", () => {
      expect(calculateZone(35, 60)).toBe("WATCH_LONG");
      expect(calculateZone(39, 51)).toBe("WATCH_LONG");
      expect(calculateZone(35, 50)).toBe("WATCH_LONG"); // boundary case
    });

    it("should NOT return WATCH_LONG when RSI >= 40", () => {
      expect(calculateZone(40, 60)).not.toBe("WATCH_LONG");
    });

    it("should NOT return WATCH_LONG when score < 50", () => {
      expect(calculateZone(35, 49)).not.toBe("WATCH_LONG");
    });
  });

  describe("WATCH_SHORT", () => {
    it("should return WATCH_SHORT when RSI > 60 and score <= -50", () => {
      expect(calculateZone(65, -60)).toBe("WATCH_SHORT");
      expect(calculateZone(61, -51)).toBe("WATCH_SHORT");
      expect(calculateZone(65, -50)).toBe("WATCH_SHORT"); // boundary case
    });

    it("should NOT return WATCH_SHORT when RSI <= 60", () => {
      expect(calculateZone(60, -60)).not.toBe("WATCH_SHORT");
    });

    it("should NOT return WATCH_SHORT when score > -50", () => {
      expect(calculateZone(65, -49)).not.toBe("WATCH_SHORT");
    });
  });

  describe("NEUTRAL", () => {
    it("should return NEUTRAL for default cases", () => {
      expect(calculateZone(50, 0)).toBe("NEUTRAL");
      expect(calculateZone(55, 30)).toBe("NEUTRAL");
      expect(calculateZone(45, -30)).toBe("NEUTRAL");
    });
  });
});

describe("getZoneColor", () => {
  it("should return correct colors for each zone", () => {
    expect(getZoneColor("GOLDEN_LONG")).toBe("#22c55e"); // green
    expect(getZoneColor("GOLDEN_SHORT")).toBe("#ef4444"); // red
    expect(getZoneColor("WATCH_LONG")).toBe("#3b82f6"); // blue
    expect(getZoneColor("WATCH_SHORT")).toBe("#f59e0b"); // amber
    expect(getZoneColor("NEUTRAL")).toBe("#9ca3af"); // gray
  });
});

describe("getZoneLabelKey", () => {
  it("should return translation keys for each zone", () => {
    expect(getZoneLabelKey("GOLDEN_LONG")).toBe("zones.goldenLong");
    expect(getZoneLabelKey("GOLDEN_SHORT")).toBe("zones.goldenShort");
    expect(getZoneLabelKey("WATCH_LONG")).toBe("zones.watchLong");
    expect(getZoneLabelKey("WATCH_SHORT")).toBe("zones.watchShort");
    expect(getZoneLabelKey("NEUTRAL")).toBe("zones.neutral");
  });
});

describe("getZoneDescKey", () => {
  it("should return description translation keys for each zone", () => {
    expect(getZoneDescKey("GOLDEN_LONG")).toBe("zones.goldenLongDesc");
    expect(getZoneDescKey("GOLDEN_SHORT")).toBe("zones.goldenShortDesc");
    expect(getZoneDescKey("WATCH_LONG")).toBe("zones.watchLongDesc");
    expect(getZoneDescKey("WATCH_SHORT")).toBe("zones.watchShortDesc");
    expect(getZoneDescKey("NEUTRAL")).toBe("zones.neutralDesc");
  });
});
