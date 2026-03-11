"""
Triple Divergence Detection with 6-Condition Verification

Divergence occurs when price and momentum indicator (RSI) move in opposite directions.
Triple divergence requires three consecutive pivot points with specific patterns.

6 Conditions for Valid Triple Divergence:

Bullish Divergence (Bottom):
1. Price pattern: P1 > P2 > P3 (three consecutive lower lows)
2. RSI pattern: RSI1 < RSI2 < RSI3 (RSI making higher lows)
3. Momentum convergence: MACD histogram areas decreasing
4. Zero cross: MACD histogram must cross zero between waves
5. Extreme origin: RSI1 < 30 (origin in oversold territory)
6. Dow structure: Rally highs during decline don't exceed pre-P1 high

Bearish Divergence (Top):
1. Price pattern: P1 < P2 < P3 (three consecutive higher highs)
2. RSI pattern: RSI1 > RSI2 > RSI3 (RSI making lower highs)
3. Momentum convergence: MACD histogram areas decreasing
4. Zero cross: MACD histogram must cross zero between waves
5. Extreme origin: RSI1 > 70 (origin in overbought territory)
6. Dow structure: Rally lows during rally don't exceed pre-P1 low
"""

from typing import List, Optional
from enum import Enum
from dataclasses import dataclass

from .pivot import PivotPoint
from .macd import calculate_histogram_area


class DivergenceType(Enum):
    """Divergence type enumeration"""
    BULLISH = "BULLISH"    # Price lower lows, RSI higher lows (buy signal)
    BEARISH = "BEARISH"    # Price higher highs, RSI lower highs (sell signal)


@dataclass
class DivergenceCondition:
    """Individual divergence condition check result"""
    name: str
    passed: bool
    description: str


@dataclass
class DivergenceResult:
    """Complete divergence detection result"""
    detected: bool                              # True if divergence detected
    divergence_type: Optional[DivergenceType]   # Type of divergence
    wave: int                                   # Wave number (1, 2, or 3)
    strength: float                             # Signal strength (0-100)
    price_level: float                          # Price at detection point
    rsi_level: float                            # RSI at detection point
    conditions: List[DivergenceCondition]       # Individual condition results
    pivot_indices: List[int]                    # Indices of pivot points
    is_triple: bool = False                     # True if triple divergence (all 6 conditions passed)
    conditions_passed: int = 0                  # Number of conditions passed


def check_price_pattern(
    pivots: List[PivotPoint],
    for_bullish: bool
) -> DivergenceCondition:
    """
    Condition 1: Check price pattern
    
    Bullish: P1 > P2 > P3 (three consecutive lower lows)
    Bearish: P1 < P2 < P3 (three consecutive higher highs)
    """
    if len(pivots) < 3:
        return DivergenceCondition(
            name="C1_Price_Pattern",
            passed=False,
            description="Not enough pivot points"
        )
    
    p1, p2, p3 = pivots[-3].price, pivots[-2].price, pivots[-1].price
    
    if for_bullish:
        passed = p1 > p2 > p3
        desc = f"Prices: {p1:.2f} > {p2:.2f} > {p3:.2f} (lower lows)"
    else:
        passed = p1 < p2 < p3
        desc = f"Prices: {p1:.2f} < {p2:.2f} < {p3:.2f} (higher highs)"
    
    return DivergenceCondition(
        name="C1_Price_Pattern",
        passed=passed,
        description=desc if passed else f"Invalid pattern: {p1:.2f}, {p2:.2f}, {p3:.2f}"
    )


def check_rsi_pattern(
    pivots: List[PivotPoint],
    for_bullish: bool
) -> DivergenceCondition:
    """
    Condition 2: Check RSI pattern
    
    Bullish: RSI1 < RSI2 < RSI3 (RSI making higher lows)
    Bearish: RSI1 > RSI2 > RSI3 (RSI making lower highs)
    """
    if len(pivots) < 3:
        return DivergenceCondition(
            name="C2_RSI_Pattern",
            passed=False,
            description="Not enough pivot points"
        )
    
    rsi_values = [p.rsi for p in pivots[-3:]]
    
    if None in rsi_values:
        return DivergenceCondition(
            name="C2_RSI_Pattern",
            passed=False,
            description="RSI values not available at pivot points"
        )
    
    r1, r2, r3 = rsi_values
    
    if for_bullish:
        passed = r1 < r2 < r3
        desc = f"RSI: {r1:.1f} < {r2:.1f} < {r3:.1f} (higher lows)"
    else:
        passed = r1 > r2 > r3
        desc = f"RSI: {r1:.1f} > {r2:.1f} > {r3:.1f} (lower highs)"
    
    return DivergenceCondition(
        name="C2_RSI_Pattern",
        passed=passed,
        description=desc if passed else f"Invalid RSI pattern: {r1:.1f}, {r2:.1f}, {r3:.1f}"
    )


def check_momentum_convergence(
    histogram: List[float],
    pivot_indices: List[int],
    lookback: int = 10
) -> DivergenceCondition:
    """
    Condition 3: Check momentum convergence
    
    MACD histogram areas should decrease between waves:
    Area1 > Area2 > Area3
    """
    if len(pivot_indices) < 3:
        return DivergenceCondition(
            name="C3_Momentum_Convergence",
            passed=False,
            description="Not enough pivot points"
        )
    
    areas = []
    for idx in pivot_indices[-3:]:
        start = max(0, idx - lookback)
        end = min(len(histogram), idx + lookback)
        area = calculate_histogram_area(histogram, start, end)
        areas.append(area)
    
    passed = areas[0] > areas[1] > areas[2]
    
    return DivergenceCondition(
        name="C3_Momentum_Convergence",
        passed=passed,
        description=f"Areas: {areas[0]:.2f} > {areas[1]:.2f} > {areas[2]:.2f}"
    )


def check_zero_cross(
    histogram: List[float],
    pivot_indices: List[int]
) -> DivergenceCondition:
    """
    Condition 4: Check zero axis cross

    MACD histogram must cross zero between each wave.
    """
    if len(pivot_indices) < 3:
        return DivergenceCondition(
            name="C4_Zero_Cross",
            passed=False,
            description="Not enough pivot points"
        )

    # Initialize variables outside conditional blocks
    cross1 = False
    cross2 = False
    crosses = []

    # Check between pivot 1 and 2
    p1, p2 = pivot_indices[-3], pivot_indices[-2]
    segment1 = histogram[p1:p2]
    cross1 = any(h * histogram[p1] < 0 for h in segment1 if h != 0)
    crosses.append(cross1)

    # Check between pivot 2 and 3
    p2, p3 = pivot_indices[-2], pivot_indices[-1]
    segment2 = histogram[p2:p3]
    cross2 = any(h * histogram[p2] < 0 for h in segment2 if h != 0)
    crosses.append(cross2)

    passed = all(crosses)

    return DivergenceCondition(
        name="C4_Zero_Cross",
        passed=passed,
        description=f"Zero crosses: P1-P2={cross1}, P2-P3={cross2}"
    )


def check_extreme_origin(
    pivots: List[PivotPoint],
    for_bullish: bool
) -> DivergenceCondition:
    """
    Condition 5: Check extreme origin
    
    Bullish: RSI1 < 30 (origin in oversold territory)
    Bearish: RSI1 > 70 (origin in overbought territory)
    """
    if len(pivots) < 3:
        return DivergenceCondition(
            name="C5_Extreme_Origin",
            passed=False,
            description="Not enough pivot points"
        )
    
    first_rsi = pivots[-3].rsi
    
    if first_rsi is None:
        return DivergenceCondition(
            name="C5_Extreme_Origin",
            passed=False,
            description="RSI value not available at first pivot"
        )
    
    if for_bullish:
        passed = first_rsi < 30
        threshold = "oversold (< 30)"
    else:
        passed = first_rsi > 70
        threshold = "overbought (> 70)"
    
    return DivergenceCondition(
        name="C5_Extreme_Origin",
        passed=passed,
        description=f"RSI1={first_rsi:.1f}, threshold: {threshold}"
    )


def check_dow_structure(
    closes: List[float],
    pivot_indices: List[int],
    for_bullish: bool
) -> DivergenceCondition:
    """
    Condition 6: Check Dow structure
    
    Bullish: Rally highs during decline don't exceed pre-P1 high
    Bearish: Rally lows during rally don't exceed pre-P1 low
    
    This ensures the trend structure is maintained.
    """
    if len(pivot_indices) < 3:
        return DivergenceCondition(
            name="C6_Dow_Structure",
            passed=False,
            description="Not enough pivot points"
        )
    
    p1_idx = pivot_indices[-3]
    p3_idx = pivot_indices[-1]
    
    # Get pre-P1 reference point
    pre_p1_start = max(0, p1_idx - 20)  # Look back 20 bars
    pre_p1_data = closes[pre_p1_start:p1_idx]
    
    if len(pre_p1_data) == 0:
        return DivergenceCondition(
            name="C6_Dow_Structure",
            passed=True,  # Assume valid if not enough data
            description="Insufficient historical data (assumed valid)"
        )
    
    # Get data between P1 and P3
    between_data = closes[p1_idx:p3_idx + 1]
    
    if for_bullish:
        # For bullish: Check that rally highs don't exceed pre-P1 high
        pre_p1_high = max(pre_p1_data)
        between_highs = [c for i, c in enumerate(between_data)]
        
        # Find local highs (simple approach: peaks above neighbors)
        rally_highs = []
        for i in range(1, len(between_highs) - 1):
            if between_highs[i] > between_highs[i-1] and between_highs[i] > between_highs[i+1]:
                rally_highs.append(between_highs[i])
        
        passed = all(h < pre_p1_high for h in rally_highs) if rally_highs else True
        desc = f"Pre-P1 high: {pre_p1_high:.2f}, Rally highs: {rally_highs}"
    else:
        # For bearish: Check that rally lows don't exceed pre-P1 low
        pre_p1_low = min(pre_p1_data)
        between_lows = [c for i, c in enumerate(between_data)]
        
        # Find local lows
        rally_lows = []
        for i in range(1, len(between_lows) - 1):
            if between_lows[i] < between_lows[i-1] and between_lows[i] < between_lows[i+1]:
                rally_lows.append(between_lows[i])
        
        passed = all(low > pre_p1_low for low in rally_lows) if rally_lows else True
        desc = f"Pre-P1 low: {pre_p1_low:.2f}, Rally lows: {rally_lows}"
    
    return DivergenceCondition(
        name="C6_Dow_Structure",
        passed=passed,
        description=desc
    )


def detect_divergence(
    closes: List[float],
    rsi: List[float],
    histogram: List[float],
    high_pivots: List[PivotPoint],
    low_pivots: List[PivotPoint],
    check_triple: bool = True
) -> Optional[DivergenceResult]:
    """
    Detect divergence (single or triple) in price and RSI data.
    
    Args:
        closes: List of closing prices
        rsi: List of RSI values
        histogram: List of MACD histogram values
        high_pivots: List of HIGH pivot points
        low_pivots: List of LOW pivot points
        check_triple: If True, check for triple divergence (6 conditions)
    
    Returns:
        DivergenceResult if divergence detected, None otherwise
    """
    # Check for Bullish Divergence (using LOW pivots)
    bullish_result = _check_divergence_type(
        closes=closes,
        rsi=rsi,
        histogram=histogram,
        pivots=low_pivots,
        for_bullish=True,
        check_triple=check_triple
    )
    
    # Check for Bearish Divergence (using HIGH pivots)
    bearish_result = _check_divergence_type(
        closes=closes,
        rsi=rsi,
        histogram=histogram,
        pivots=high_pivots,
        for_bullish=False,
        check_triple=check_triple
    )
    
    # Return the stronger signal
    if bullish_result and bearish_result:
        return bullish_result if bullish_result.strength > bearish_result.strength else bearish_result
    
    return bullish_result or bearish_result


def _check_divergence_type(
    closes: List[float],
    rsi: List[float],
    histogram: List[float],
    pivots: List[PivotPoint],
    for_bullish: bool,
    check_triple: bool
) -> Optional[DivergenceResult]:
    """Internal helper to check for specific divergence type"""
    
    if len(pivots) < 2:  # Need at least 2 pivots for single divergence
        return None
    
    pivot_type = DivergenceType.BULLISH if for_bullish else DivergenceType.BEARISH
    
    # For triple divergence, need 3 pivots
    if check_triple and len(pivots) < 3:
        check_triple = False
    
    conditions = []
    
    # C1: Price Pattern
    c1 = check_price_pattern(pivots, for_bullish)
    conditions.append(c1)
    
    # C2: RSI Pattern
    c2 = check_rsi_pattern(pivots, for_bullish)
    conditions.append(c2)
    
    if not (c1.passed and c2.passed):
        return None  # Basic divergence not detected
    
    if check_triple:
        pivot_indices = [p.index for p in pivots[-3:]]
        
        # C3: Momentum Convergence
        c3 = check_momentum_convergence(histogram, pivot_indices)
        conditions.append(c3)
        
        # C4: Zero Cross
        c4 = check_zero_cross(histogram, pivot_indices)
        conditions.append(c4)
        
        # C5: Extreme Origin
        c5 = check_extreme_origin(pivots, for_bullish)
        conditions.append(c5)
        
        # C6: Dow Structure
        c6 = check_dow_structure(closes, pivot_indices, for_bullish)
        conditions.append(c6)
        
        # Calculate strength based on conditions passed
        passed_count = sum(1 for c in conditions if c.passed)
        strength = (passed_count / len(conditions)) * 100
    else:
        # Simple divergence strength
        last_pivot = pivots[-1]
        prev_pivot = pivots[-2]
        
        # Strength based on RSI divergence magnitude
        rsi_diff = abs(last_pivot.rsi - prev_pivot.rsi) if last_pivot.rsi and prev_pivot.rsi else 0
        strength = min(100, rsi_diff * 5)
    
    last_pivot = pivots[-1]

    # Calculate conditions passed
    passed_count = sum(1 for c in conditions if c.passed)

    # is_triple: all 6 conditions passed (only for triple divergence check)
    is_triple = check_triple and passed_count == 6

    # Calculate wave number: 1, 2, or 3 (max 3 for triple divergence)
    if len(pivots) >= 3:
        wave = min(len(pivots[-3:]), 3)  # Cap at 3 for triple divergence
    else:
        wave = len(pivots)

    return DivergenceResult(
        detected=all(c.passed for c in conditions if c.name in ["C1_Price_Pattern", "C2_RSI_Pattern"]),
        divergence_type=pivot_type,
        wave=wave,
        strength=strength,
        price_level=last_pivot.price,
        rsi_level=last_pivot.rsi if last_pivot.rsi else 50.0,
        conditions=conditions,
        pivot_indices=[p.index for p in pivots[-3:]] if len(pivots) >= 3 else [p.index for p in pivots],
        is_triple=is_triple,
        conditions_passed=passed_count
    )
