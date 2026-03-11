"""
Signal Scoring System

The scoring system calculates a comprehensive signal score based on multiple factors:
1. RSI deviation from neutral (50)
2. Divergence strength
3. MACD confirmation

Score range: [-100, +100]
- Positive scores indicate bullish signals
- Negative scores indicate bearish signals
- Higher absolute values indicate stronger signals

Zone Classification:
- GOLDEN_LONG: RSI < 30 and Score >= 80 (A+ bullish divergence)
- GOLDEN_SHORT: RSI > 70 and Score <= -80 (A+ bearish divergence)
- WATCH_LONG: RSI < 40 and Score >= 50 (B bullish)
- WATCH_SHORT: RSI > 60 and Score <= -50 (B bearish)
- NEUTRAL: All other conditions
"""

from typing import Optional
from dataclasses import dataclass
from enum import Enum

from .divergence import DivergenceResult, DivergenceType


class SignalZone(Enum):
    """Signal zone classification"""
    GOLDEN_LONG = "GOLDEN_LONG"      # A+ bullish divergence
    GOLDEN_SHORT = "GOLDEN_SHORT"    # A+ bearish divergence
    WATCH_LONG = "WATCH_LONG"        # B bullish
    WATCH_SHORT = "WATCH_SHORT"      # B bearish
    NEUTRAL = "NEUTRAL"              # No signal


@dataclass
class SignalScore:
    """Complete signal score result"""
    score: int                           # Final score [-100, +100]
    zone: SignalZone                     # Zone classification
    rsi_deviation: float                 # RSI deviation from 50
    divergence_bonus: float              # Divergence strength contribution
    macd_bonus: float                    # MACD confirmation contribution
    direction: str                       # 'BULLISH', 'BEARISH', or 'NEUTRAL'


# Weight configuration
WEIGHTS = {
    'rsi_deviation': 0.4,      # Weight for RSI deviation
    'divergence': 0.4,         # Weight for divergence strength
    'macd': 0.2,               # Weight for MACD confirmation
}

# Zone thresholds
ZONE_THRESHOLDS = {
    'golden_long': {'rsi_max': 30, 'score_min': 80},
    'golden_short': {'rsi_min': 70, 'score_max': -80},
    'watch_long': {'rsi_max': 40, 'score_min': 50},
    'watch_short': {'rsi_min': 60, 'score_max': -50},
}


def calculate_rsi_deviation_score(rsi: float) -> float:
    """
    Calculate score based on RSI deviation from neutral (50).
    
    - RSI = 50 → Score = 0 (neutral)
    - RSI = 30 → Score = +40 (bullish)
    - RSI = 70 → Score = -40 (bearish)
    
    Args:
        rsi: Current RSI value
    
    Returns:
        Score contribution from RSI deviation
    """
    deviation = 50 - rsi  # Positive when oversold, negative when overbought
    
    # Scale deviation: max 40 points contribution
    # At RSI=30 or RSI=70, deviation is ±20
    # So we scale by 2 to get max ±40
    score = deviation * 2
    
    return max(-40, min(40, score))


def calculate_divergence_bonus(
    divergence: Optional[DivergenceResult]
) -> float:
    """
    Calculate bonus score from detected divergence.
    
    Args:
        divergence: Divergence detection result
    
    Returns:
        Score contribution from divergence (0 to ±40)
    """
    if divergence is None or not divergence.detected:
        return 0.0
    
    # Base bonus from divergence strength
    base_bonus = divergence.strength * 0.4  # Max 40 points
    
    # Direction: Bullish divergence = positive, Bearish = negative
    if divergence.divergence_type == DivergenceType.BULLISH:
        return base_bonus
    elif divergence.divergence_type == DivergenceType.BEARISH:
        return -base_bonus
    
    return 0.0


def calculate_macd_bonus(
    macd_histogram: float,
    macd_trend: Optional[str] = None
) -> float:
    """
    Calculate bonus score from MACD confirmation.
    
    Args:
        macd_histogram: Current MACD histogram value
        macd_trend: Optional trend indicator ('BULLISH', 'BEARISH', 'NEUTRAL')
    
    Returns:
        Score contribution from MACD (0 to ±20)
    """
    if macd_histogram == 0:
        return 0.0
    
    # Base bonus from histogram direction and magnitude
    # Normalize histogram (assume typical range ±100 for crypto)
    normalized = max(-1, min(1, macd_histogram / 100))
    bonus = normalized * 20
    
    return bonus


def classify_zone(
    rsi: float,
    score: int,
    divergence: Optional[DivergenceResult] = None
) -> SignalZone:
    """
    Classify signal into zone based on RSI, score, and divergence.

    Classification rules:
    - GOLDEN zones require: extreme RSI + high score + triple divergence
    - WATCH zones require: RSI in deviation territory + moderate score

    Args:
        rsi: Current RSI value
        score: Calculated signal score
        divergence: Optional divergence detection result

    Returns:
        SignalZone classification
    """
    # Get thresholds from configuration
    golden_long = ZONE_THRESHOLDS['golden_long']
    golden_short = ZONE_THRESHOLDS['golden_short']
    watch_long = ZONE_THRESHOLDS['watch_long']
    watch_short = ZONE_THRESHOLDS['watch_short']

    # Check for triple divergence
    has_triple_bullish = (
        divergence is not None and
        divergence.detected and
        divergence.divergence_type == DivergenceType.BULLISH and
        divergence.is_triple
    )
    has_triple_bearish = (
        divergence is not None and
        divergence.detected and
        divergence.divergence_type == DivergenceType.BEARISH and
        divergence.is_triple
    )

    # Bullish zones (positive score, oversold RSI)
    # GOLDEN_LONG requires: RSI < 30 + Score >= 80 + Triple bullish divergence
    if rsi < golden_long['rsi_max'] and score >= golden_long['score_min'] and has_triple_bullish:
        return SignalZone.GOLDEN_LONG
    # WATCH_LONG requires: RSI < 40 + Score >= 50 (no divergence requirement)
    if rsi < watch_long['rsi_max'] and score >= watch_long['score_min']:
        return SignalZone.WATCH_LONG

    # Bearish zones (negative score, overbought RSI)
    # GOLDEN_SHORT requires: RSI > 70 + Score <= -80 + Triple bearish divergence
    if rsi > golden_short['rsi_min'] and score <= golden_short['score_max'] and has_triple_bearish:
        return SignalZone.GOLDEN_SHORT
    # WATCH_SHORT requires: RSI > 60 + Score <= -50 (no divergence requirement)
    if rsi > watch_short['rsi_min'] and score <= watch_short['score_max']:
        return SignalZone.WATCH_SHORT

    return SignalZone.NEUTRAL


def calculate_signal_score(
    rsi: float,
    divergence: Optional[DivergenceResult] = None,
    macd_histogram: float = 0.0,
    macd_trend: Optional[str] = None
) -> SignalScore:
    """
    Calculate comprehensive signal score.

    Formula:
    Score = W1 × RSI_Deviation + W2 × Divergence_Bonus + W3 × MACD_Bonus

    When no divergence is detected, RSI contribution is boosted to compensate.

    Args:
        rsi: Current RSI value
        divergence: Optional divergence detection result
        macd_histogram: Current MACD histogram value
        macd_trend: Optional MACD trend indicator

    Returns:
        SignalScore with complete scoring breakdown
    """
    # Calculate individual components
    rsi_score = calculate_rsi_deviation_score(rsi)
    div_score = calculate_divergence_bonus(divergence)
    macd_score = calculate_macd_bonus(macd_histogram, macd_trend)

    # Adjust weights based on whether divergence is detected
    # When no divergence, RSI and MACD carry more weight
    has_divergence = divergence is not None and divergence.detected

    if has_divergence:
        # Standard weighted sum: RSI 40%, Divergence 40%, MACD 20%
        raw_score = (
            rsi_score * WEIGHTS['rsi_deviation'] +
            abs(div_score) * WEIGHTS['divergence'] * (1 if div_score >= 0 else -1) +
            abs(macd_score) * WEIGHTS['macd'] * (1 if macd_score >= 0 else -1)
        )
    else:
        # Boost RSI contribution when no divergence: RSI 60%, MACD 40%
        # Scale RSI score to full range for better zone classification
        rsi_boosted = rsi_score * 2.5  # Max ±100 from RSI alone
        macd_contribution = abs(macd_score) * 2.0 * (1 if macd_score >= 0 else -1)
        raw_score = rsi_boosted * 0.6 + macd_contribution * 0.4

    # Round and clamp to [-100, 100]
    final_score = int(max(-100, min(100, round(raw_score))))

    # Classify zone (pass divergence for triple divergence check)
    zone = classify_zone(rsi, final_score, divergence)

    # Determine direction
    if final_score > 0:
        direction = "BULLISH"
    elif final_score < 0:
        direction = "BEARISH"
    else:
        direction = "NEUTRAL"

    return SignalScore(
        score=final_score,
        zone=zone,
        rsi_deviation=rsi_score,
        divergence_bonus=div_score,
        macd_bonus=macd_score,
        direction=direction
    )


def get_signal_description(score: int, zone: SignalZone) -> str:
    """
    Get human-readable signal description.
    
    Args:
        score: Signal score
        zone: Signal zone
    
    Returns:
        Description string
    """
    descriptions = {
        SignalZone.GOLDEN_LONG: "A+ 底背离信号 - 强烈看涨",
        SignalZone.GOLDEN_SHORT: "A+ 顶背离信号 - 强烈看跌",
        SignalZone.WATCH_LONG: "B级做多信号 - 持续观察",
        SignalZone.WATCH_SHORT: "B级做空信号 - 持续观察",
        SignalZone.NEUTRAL: "无明确信号 - 中性区域",
    }
    
    return descriptions.get(zone, "未知信号类型")


def format_score_report(signal: SignalScore) -> str:
    """
    Format a detailed score report.
    
    Args:
        signal: SignalScore object
    
    Returns:
        Formatted report string
    """
    lines = [
        f"Signal Score: {signal.score:+d}",
        f"Zone: {signal.zone.value}",
        f"Direction: {signal.direction}",
        "",
        "Score Breakdown:",
        f"  RSI Deviation: {signal.rsi_deviation:+.1f}",
        f"  Divergence Bonus: {signal.divergence_bonus:+.1f}",
        f"  MACD Bonus: {signal.macd_bonus:+.1f}",
        "",
        f"Description: {get_signal_description(signal.score, signal.zone)}",
    ]
    
    return "\n".join(lines)
