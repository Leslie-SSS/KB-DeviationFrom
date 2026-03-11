"""Tests for Signal Scoring"""

import pytest
from algorithms.scoring import (
    calculate_signal_score,
    calculate_rsi_deviation_score,
    calculate_divergence_bonus,
    calculate_macd_bonus,
    classify_zone,
    SignalScore,
    SignalZone,
)
from algorithms.divergence import DivergenceResult, DivergenceType


class TestRSIDeviationScore:
    """Test RSI deviation score calculation"""

    def test_neutral_rsi_returns_zero(self):
        """Test that neutral RSI (50) returns zero score"""
        score = calculate_rsi_deviation_score(50.0)
        assert score == 0.0

    def test_oversold_rsi_positive_score(self):
        """Test that oversold RSI gives positive score"""
        score = calculate_rsi_deviation_score(30.0)
        assert score > 0  # Bullish signal

    def test_overbought_rsi_negative_score(self):
        """Test that overbought RSI gives negative score"""
        score = calculate_rsi_deviation_score(70.0)
        assert score < 0  # Bearish signal

    def test_extreme_oversold_max_score(self):
        """Test extreme oversold gives max positive score"""
        score = calculate_rsi_deviation_score(10.0)
        assert score == 40.0  # Max bullish score

    def test_extreme_overbought_min_score(self):
        """Test extreme overbought gives max negative score"""
        score = calculate_rsi_deviation_score(90.0)
        assert score == -40.0  # Max bearish score


class TestZoneClassification:
    """Test zone classification"""

    def test_golden_long_zone_with_triple_divergence(self):
        """Test Golden Long zone classification - requires triple divergence"""
        # Mock triple bullish divergence
        mock_divergence = DivergenceResult(
            detected=True,
            divergence_type=DivergenceType.BULLISH,
            wave=3,
            strength=100.0,
            price_level=100.0,
            rsi_level=25.0,
            conditions=[],
            pivot_indices=[10, 20, 30],
            is_triple=True,
            conditions_passed=6
        )
        zone = classify_zone(rsi=25.0, score=85, divergence=mock_divergence)
        assert zone == SignalZone.GOLDEN_LONG

    def test_golden_short_zone_with_triple_divergence(self):
        """Test Golden Short zone classification - requires triple divergence"""
        # Mock triple bearish divergence
        mock_divergence = DivergenceResult(
            detected=True,
            divergence_type=DivergenceType.BEARISH,
            wave=3,
            strength=100.0,
            price_level=100.0,
            rsi_level=75.0,
            conditions=[],
            pivot_indices=[10, 20, 30],
            is_triple=True,
            conditions_passed=6
        )
        zone = classify_zone(rsi=75.0, score=-85, divergence=mock_divergence)
        assert zone == SignalZone.GOLDEN_SHORT

    def test_golden_long_without_triple_divergence(self):
        """Test that GOLDEN_LONG requires triple divergence"""
        # No divergence - should be WATCH_LONG, not GOLDEN_LONG
        zone = classify_zone(rsi=25.0, score=85, divergence=None)
        assert zone == SignalZone.WATCH_LONG

        # Non-triple divergence - should be WATCH_LONG
        mock_divergence = DivergenceResult(
            detected=True,
            divergence_type=DivergenceType.BULLISH,
            wave=2,
            strength=50.0,
            price_level=100.0,
            rsi_level=25.0,
            conditions=[],
            pivot_indices=[10, 20],
            is_triple=False,  # Not triple!
            conditions_passed=2
        )
        zone = classify_zone(rsi=25.0, score=85, divergence=mock_divergence)
        assert zone == SignalZone.WATCH_LONG

    def test_golden_short_without_triple_divergence(self):
        """Test that GOLDEN_SHORT requires triple divergence"""
        # No divergence - should be WATCH_SHORT, not GOLDEN_SHORT
        zone = classify_zone(rsi=75.0, score=-85, divergence=None)
        assert zone == SignalZone.WATCH_SHORT

    def test_watch_long_zone(self):
        """Test Watch Long zone classification"""
        zone = classify_zone(rsi=35.0, score=55)
        assert zone == SignalZone.WATCH_LONG

    def test_watch_short_zone(self):
        """Test Watch Short zone classification"""
        zone = classify_zone(rsi=65.0, score=-55)
        assert zone == SignalZone.WATCH_SHORT

    def test_neutral_zone(self):
        """Test Neutral zone classification"""
        zone = classify_zone(rsi=50.0, score=0)
        assert zone == SignalZone.NEUTRAL


class TestSignalScore:
    """Test complete signal scoring"""

    def test_bullish_signal(self):
        """Test bullish signal generation - RSI alone gives score ~40, needs 50+ for WATCH_LONG"""
        result = calculate_signal_score(
            rsi=25.0,
            divergence=None,
            macd_histogram=5.0
        )

        assert isinstance(result, SignalScore)
        assert result.score > 0  # Score should be positive (bullish)
        assert result.direction == "BULLISH"
        # Note: Score is ~41 (40 from RSI + 1 from MACD)
        # WATCH_LONG requires RSI < 40 AND Score >= 50
        # So this will be NEUTRAL zone (score too low)

    def test_bearish_signal(self):
        """Test bearish signal generation - RSI alone gives score ~-40, needs -50+ for WATCH_SHORT"""
        result = calculate_signal_score(
            rsi=75.0,
            divergence=None,
            macd_histogram=-5.0
        )

        assert isinstance(result, SignalScore)
        assert result.score < 0  # Score should be negative (bearish)
        assert result.direction == "BEARISH"
        # Note: Score is ~-41 (-40 from RSI + -1 from MACD)
        # WATCH_SHORT requires RSI > 60 AND Score <= -50
        # So this will be NEUTRAL zone (score not negative enough)

    def test_neutral_signal(self):
        """Test neutral signal generation"""
        result = calculate_signal_score(
            rsi=50.0,
            divergence=None,
            macd_histogram=0.0
        )

        assert isinstance(result, SignalScore)
        assert result.direction == "NEUTRAL"
        assert result.zone == SignalZone.NEUTRAL

    def test_score_bounded(self):
        """Test that score is bounded between -100 and 100"""
        # Test with extreme values
        result = calculate_signal_score(
            rsi=10.0,
            divergence=None,
            macd_histogram=100.0
        )
        assert -100 <= result.score <= 100

        result = calculate_signal_score(
            rsi=90.0,
            divergence=None,
            macd_histogram=-100.0
        )
        assert -100 <= result.score <= 100


class TestMACDBonus:
    """Test MACD bonus calculation"""

    def test_positive_histogram_positive_bonus(self):
        """Test positive histogram gives positive bonus"""
        bonus = calculate_macd_bonus(50.0)
        assert bonus > 0

    def test_negative_histogram_negative_bonus(self):
        """Test negative histogram gives negative bonus"""
        bonus = calculate_macd_bonus(-50.0)
        assert bonus < 0

    def test_zero_histogram_zero_bonus(self):
        """Test zero histogram gives zero bonus"""
        bonus = calculate_macd_bonus(0.0)
        assert bonus == 0.0

    def test_large_histogram_capped(self):
        """Test large histogram values are capped"""
        bonus = calculate_macd_bonus(1000.0)
        assert abs(bonus) <= 20  # Max bonus is 20


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
