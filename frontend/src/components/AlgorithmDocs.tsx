import { useTranslation } from "react-i18next";
import {
  TrendingUp,
  TrendingDown,
  Activity,
  BarChart3,
  Sigma,
  Target,
  Zap,
} from "lucide-react";

export function AlgorithmDocs() {
  const { t } = useTranslation();

  const ALGORITHMS = [
    {
      icon: Activity,
      titleKey: "algorithm.rsi.title",
      formula: "RS = AvgGain / AvgLoss,  RSI = 100 - 100/(1+RS)",
      where: "AvgGain/AvgLoss using Wilder smoothing (period=14)",
      descriptionKey: "algorithm.rsi.description",
      color: "from-purple-500 to-purple-600",
    },
    {
      icon: BarChart3,
      titleKey: "algorithm.macd.title",
      formula: "DIF = EMA(12) - EMA(26), DEA = EMA(DIF, 9), MACD = DIF - DEA",
      where: "EMA = Priceₜ × K + EMAₜ₋₁ × (1-K), K = 2/(N+1)",
      descriptionKey: "algorithm.macd.description",
      color: "from-blue-500 to-blue-600",
    },
    {
      icon: Target,
      titleKey: "algorithm.pivot.title",
      formula: "Pivot = Close[i-2,i+2] extreme point",
      where:
        "Window: left 2 + current + right 2, wait for right 2 bars to close for confirmation",
      descriptionKey: "algorithm.pivot.description",
      color: "from-cyan-500 to-cyan-600",
    },
    {
      icon: TrendingUp,
      titleKey: "algorithm.bullish.title",
      formula: "Price_Low₂ < Price_Low₁ AND RSI_Low₂ > RSI_Low₁",
      where: "Price makes new low but RSI doesn't, and RSI origin < 30",
      descriptionKey: "algorithm.bullish.description",
      color: "from-green-500 to-green-600",
    },
    {
      icon: TrendingDown,
      titleKey: "algorithm.bearish.title",
      formula: "Price_High₂ > Price_High₁ AND RSI_High₂ < RSI_High₁",
      where: "Price makes new high but RSI doesn't, and RSI origin > 70",
      descriptionKey: "algorithm.bearish.description",
      color: "from-red-500 to-red-600",
    },
    {
      icon: Sigma,
      titleKey: "algorithm.scoring.title",
      formula:
        "Score = W₁×|RSI Deviation| + W₂×Divergence Strength + W₃×MACD Confirmation",
      where:
        "W represents weight coefficients, comprehensive multi-dimensional factor calculation",
      descriptionKey: "algorithm.scoring.description",
      color: "from-orange-500 to-orange-600",
    },
  ];

  const TRIPLE_DIVERGENCE = [
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition1",
      descKey: "algorithm.tripleDivergence.conditions.condition1Desc",
      formula: "P₁ > P₂ > P₃ (three consecutive lows)",
    },
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition2",
      descKey: "algorithm.tripleDivergence.conditions.condition2Desc",
      formula: "RSI₁ < RSI₂ < RSI₃",
    },
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition3",
      descKey: "algorithm.tripleDivergence.conditions.condition3Desc",
      formula:
        "Σ|MACD_Hist(Wave1)| > Σ|MACD_Hist(Wave2)| > Σ|MACD_Hist(Wave3)|",
    },
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition4",
      descKey: "algorithm.tripleDivergence.conditions.condition4Desc",
      formula: "MACD_Histogram must cross zero axis between waves",
    },
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition5",
      descKey: "algorithm.tripleDivergence.conditions.condition5Desc",
      formula: "RSI₁ < 30 (bullish) or RSI₁ > 70 (bearish)",
    },
    {
      labelKey: "algorithm.tripleDivergence.conditions.condition6",
      descKey: "algorithm.tripleDivergence.conditions.condition6Desc",
      formula: "During P₁ to P₃, rebound high must not exceed high before P₁",
    },
  ];

  return (
    <section className="bg-gradient-to-b from-slate-50 to-white border-t border-gray-200">
      <div className="max-w-screen-2xl mx-auto px-6 py-12">
        {/* Header */}
        <div className="text-center mb-10">
          <h2 className="text-2xl font-bold text-gray-900 mb-2">
            {t("algorithm.title")}
          </h2>
          <p className="text-gray-500 max-w-2xl mx-auto">
            {t("algorithm.subtitle")}
          </p>
        </div>

        {/* Algorithm Cards */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
          {ALGORITHMS.map((algo, index) => {
            const Icon = algo.icon;
            return (
              <div
                key={index}
                className="bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-shadow overflow-hidden"
              >
                {/* Card Header */}
                <div
                  className={`px-4 py-2.5 bg-gradient-to-r ${algo.color} text-white`}
                >
                  <div className="flex items-center gap-2.5">
                    <div className="w-7 h-7 bg-white/20 rounded-lg flex items-center justify-center">
                      <Icon className="w-3.5 h-3.5" />
                    </div>
                    <h3 className="font-semibold text-xs">
                      {t(algo.titleKey)}
                    </h3>
                  </div>
                </div>

                {/* Card Body */}
                <div className="p-4">
                  {/* Formula */}
                  <div className="mb-3">
                    <div className="text-[10px] text-gray-400 uppercase tracking-wide mb-1">
                      {t("algorithm.formula")}
                    </div>
                    <div className="bg-slate-50 rounded-lg px-2.5 py-1.5 font-mono text-xs text-gray-800 border border-slate-100">
                      {algo.formula}
                    </div>
                  </div>

                  {/* Where clause */}
                  <div className="mb-3">
                    <div className="text-[10px] text-gray-400 uppercase tracking-wide mb-1">
                      {t("algorithm.parameters")}
                    </div>
                    <p className="text-[11px] text-gray-600 leading-relaxed">
                      {algo.where}
                    </p>
                  </div>

                  {/* Description */}
                  <div className="pt-2.5 border-t border-gray-100">
                    <p className="text-[11px] text-gray-500">
                      {t(algo.descriptionKey)}
                    </p>
                  </div>
                </div>
              </div>
            );
          })}
        </div>

        {/* Triple Divergence Verification */}
        <div className="mt-8 bg-gradient-to-r from-blue-50 to-indigo-50 rounded-xl border border-blue-100 p-6">
          <div className="flex items-center gap-2 mb-4">
            <div className="w-8 h-8 bg-blue-500 rounded-lg flex items-center justify-center">
              <Zap className="w-4 h-4 text-white" />
            </div>
            <div>
              <h3 className="font-semibold text-gray-900">
                {t("algorithm.tripleDivergence.title")}
              </h3>
              <p className="text-xs text-gray-500">
                {t("algorithm.tripleDivergence.subtitle")}
              </p>
            </div>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
            {TRIPLE_DIVERGENCE.map((item, index) => (
              <div
                key={index}
                className="flex items-start gap-2 p-3 bg-white rounded-lg border border-blue-100"
              >
                <span className="px-1.5 py-0.5 bg-blue-500 text-white text-[10px] font-bold rounded">
                  {t(item.labelKey)}
                </span>
                <div className="flex-1">
                  <div className="font-medium text-gray-800 text-xs">
                    {t(item.descKey)}
                  </div>
                  <div className="font-mono text-[10px] text-gray-500 mt-0.5">
                    {item.formula}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Zone Explanation */}
        <div className="mt-6 bg-white rounded-xl border border-gray-200 p-5">
          <h3 className="font-semibold text-gray-900 mb-4 flex items-center gap-2">
            <span className="w-2 h-2 bg-blue-500 rounded-full"></span>
            {t("algorithm.zoneRules.title")}
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3">
            <div className="flex items-start gap-2.5 p-3 bg-green-50 rounded-lg border border-green-100">
              <div className="w-2.5 h-2.5 bg-green-500 rounded-full mt-0.5 flex-shrink-0"></div>
              <div>
                <div className="font-semibold text-green-700 text-xs">
                  {t("algorithm.zoneRules.goldenLong.title")}
                </div>
                <div className="font-mono text-[10px] text-green-600 mt-0.5">
                  {t("algorithm.zoneRules.goldenLong.formula")}
                </div>
                <div className="text-[10px] text-gray-500 mt-0.5">
                  {t("algorithm.zoneRules.goldenLong.description")}
                </div>
              </div>
            </div>
            <div className="flex items-start gap-2.5 p-3 bg-red-50 rounded-lg border border-red-100">
              <div className="w-2.5 h-2.5 bg-red-500 rounded-full mt-0.5 flex-shrink-0"></div>
              <div>
                <div className="font-semibold text-red-700 text-xs">
                  {t("algorithm.zoneRules.goldenShort.title")}
                </div>
                <div className="font-mono text-[10px] text-red-600 mt-0.5">
                  {t("algorithm.zoneRules.goldenShort.formula")}
                </div>
                <div className="text-[10px] text-gray-500 mt-0.5">
                  {t("algorithm.zoneRules.goldenShort.description")}
                </div>
              </div>
            </div>
            <div className="flex items-start gap-2.5 p-3 bg-emerald-50 rounded-lg border border-emerald-100">
              <div className="w-2.5 h-2.5 bg-emerald-500 rounded-full mt-0.5 flex-shrink-0"></div>
              <div>
                <div className="font-semibold text-emerald-700 text-xs">
                  {t("algorithm.zoneRules.watchLong.title")}
                </div>
                <div className="font-mono text-[10px] text-emerald-600 mt-0.5">
                  {t("algorithm.zoneRules.watchLong.formula")}
                </div>
                <div className="text-[10px] text-gray-500 mt-0.5">
                  {t("algorithm.zoneRules.watchLong.description")}
                </div>
              </div>
            </div>
            <div className="flex items-start gap-2.5 p-3 bg-rose-50 rounded-lg border border-rose-100">
              <div className="w-2.5 h-2.5 bg-rose-500 rounded-full mt-0.5 flex-shrink-0"></div>
              <div>
                <div className="font-semibold text-rose-700 text-xs">
                  {t("algorithm.zoneRules.watchShort.title")}
                </div>
                <div className="font-mono text-[10px] text-rose-600 mt-0.5">
                  {t("algorithm.zoneRules.watchShort.formula")}
                </div>
                <div className="text-[10px] text-gray-500 mt-0.5">
                  {t("algorithm.zoneRules.watchShort.description")}
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Disclaimer */}
        <div className="mt-6 text-center">
          <p className="text-[11px] text-gray-400">
            ⚠️
            {t("algorithm.disclaimer")}
          </p>
        </div>
      </div>
    </section>
  );
}
