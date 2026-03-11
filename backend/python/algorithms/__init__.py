"""Algorithm modules for technical analysis"""

# RSI
from .rsi import (
    calculate_rsi,
    calculate_wilder_rsi,
    is_oversold,
    is_overbought,
    get_rsi_zone,
    RSIResult,
)

# MACD
from .macd import (
    calculate_macd,
    calculate_ema,
    calculate_histogram_area,
    get_macd_signal,
    MACDResult,
)

# Pivot
from .pivot import (
    detect_pivots,
    detect_pivots_with_rsi,
    get_recent_pivots,
    is_pivot_structure_valid,
    PivotPoint,
    PivotType,
)

# Divergence
from .divergence import (
    check_price_pattern,
    check_rsi_pattern,
    check_momentum_convergence,
    check_zero_cross,
    check_extreme_origin,
    check_dow_structure,
    detect_divergence,
    DivergenceCondition,
    DivergenceResult,
    DivergenceType,
)

# Scoring
from .scoring import (
    calculate_signal_score,
    calculate_rsi_deviation_score,
    calculate_divergence_bonus,
    calculate_macd_bonus,
    classify_zone,
    get_signal_description,
    format_score_report,
    SignalScore,
    SignalZone,
)

__all__ = [
    # RSI
    "calculate_rsi",
    "calculate_wilder_rsi",
    "is_oversold",
    "is_overbought",
    "get_rsi_zone",
    "RSIResult",
    # MACD
    "calculate_macd",
    "calculate_ema",
    "calculate_histogram_area",
    "get_macd_signal",
    "MACDResult",
    # Pivot
    "detect_pivots",
    "detect_pivots_with_rsi",
    "get_recent_pivots",
    "is_pivot_structure_valid",
    "PivotPoint",
    "PivotType",
    # Divergence
    "check_price_pattern",
    "check_rsi_pattern",
    "check_momentum_convergence",
    "check_zero_cross",
    "check_extreme_origin",
    "check_dow_structure",
    "detect_divergence",
    "DivergenceCondition",
    "DivergenceResult",
    "DivergenceType",
    # Scoring
    "calculate_signal_score",
    "calculate_rsi_deviation_score",
    "calculate_divergence_bonus",
    "calculate_macd_bonus",
    "classify_zone",
    "get_signal_description",
    "format_score_report",
    "SignalScore",
    "SignalZone",
]
