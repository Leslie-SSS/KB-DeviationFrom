import "../../i18n";
import { act, render, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { QuadrantChart } from "../QuadrantChart";
import { useQuadrantStore } from "../../store/quadrantStore";

const chartOn = vi.fn();
const chartOff = vi.fn();
const chartSetOption = vi.fn();
const chartResize = vi.fn();
const chartDispose = vi.fn();

vi.mock("echarts", () => ({
  init: vi.fn(() => ({
    setOption: chartSetOption,
    off: chartOff,
    on: chartOn,
    resize: chartResize,
    dispose: chartDispose,
  })),
}));

describe("QuadrantChart", () => {
  beforeEach(() => {
    Object.defineProperty(HTMLElement.prototype, "clientWidth", {
      configurable: true,
      get: () => 1200,
    });
    Object.defineProperty(HTMLElement.prototype, "clientHeight", {
      configurable: true,
      get: () => 720,
    });

    chartOn.mockClear();
    chartOff.mockClear();
    chartSetOption.mockClear();
    chartResize.mockClear();
    chartDispose.mockClear();

    useQuadrantStore.setState({
      points: [
        {
          id: "BTCUSDT_1d",
          symbol: "BTCUSDT",
          interval: "1d",
          rsi: 28,
          score: 82,
          zone: "GOLDEN_LONG",
          price: 65000,
          change24h: 5.5,
          volume24h: 1234567,
          divergenceStrength: 92,
          detectedAt: "2026-03-11T09:00:00.000Z",
          lastUpdate: "2026-03-11T09:05:00.000Z",
        },
      ],
      filters: {
        interval: "ALL",
        minScore: 0,
        showNeutral: true,
        symbolFilter: "",
      },
      loading: false,
      error: null,
      refreshData: vi.fn(async () => {}),
    });
  });

  it("opens drawer with the full point from store", async () => {
    const openDrawer = vi.fn();
    useQuadrantStore.setState({ openDrawer });

    render(<QuadrantChart />);

    await waitFor(() =>
      expect(chartOn).toHaveBeenCalledWith("click", expect.any(Function)),
    );
    const clickHandler = chartOn.mock.calls.find(
      ([eventName]) => eventName === "click",
    )?.[1];

    expect(clickHandler).toBeTypeOf("function");

    act(() => {
      clickHandler?.({
        componentType: "series",
        seriesType: "scatter",
        data: [28, 82, "BTCUSDT", "1d", "GOLDEN_LONG", 65000, "BTCUSDT_1d"],
      });
    });

    expect(openDrawer).toHaveBeenCalledWith(
      expect.objectContaining({
        id: "BTCUSDT_1d",
        change24h: 5.5,
        volume24h: 1234567,
        divergenceStrength: 92,
        detectedAt: "2026-03-11T09:00:00.000Z",
      }),
    );
  });
});
