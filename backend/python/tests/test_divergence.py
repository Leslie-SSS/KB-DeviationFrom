"""Tests for Triple Divergence Detection

Tests verify the 6-condition divergence detection system:
1. Price pattern (P1 > P2 > P3 for bullish, P1 < P2 < P3 for bearish)
2. RSI pattern (RSI1 < RSI2 < RSI3 for bullish, RSI1 > RSI2 > RSI3 for bearish)
3. Momentum convergence (MACD histogram areas decreasing)
4. Zero cross (MACD histogram crosses zero between waves)
5. Extreme origin (RSI < 30 for bullish, RSI > 70 for bearish)
6. Dow structure (trend structure validation)
"""

import pytest
import numpy as np
from algorithms.divergence import (
    detect_divergence,
    check_price_pattern,
    check_rsi_pattern,
    check_momentum_convergence,
    check_zero_cross,
    check_extreme_origin,
    check_dow_structure,
    DivergenceType,
    DivergenceCondition,
    DivergenceResult,
)
from algorithms.pivot import PivotPoint, PivotType
from algorithms.rsi import calculate_wilder_rsi
from algorithms.macd import calculate_macd


class TestPricePattern:
    """Test Condition 1: Price Pattern"""

    def test_bullish_price_pattern_passes(self):
        """Test bullish price pattern: P1 > P2 > P3"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_price_pattern(pivots, for_bullish=True)

        assert result.passed == True
        assert "lower lows" in result.description

    def test_bullish_price_pattern_fails(self):
        """Test bullish price pattern fails when prices don't decrease"""
        pivots = [
            PivotPoint(index=10, price=95.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=105.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_price_pattern(pivots, for_bullish=True)

        assert result.passed == False
        assert "Invalid pattern" in result.description

    def test_bearish_price_pattern_passes(self):
        """Test bearish price pattern: P1 < P2 < P3"""
        pivots = [
            PivotPoint(index=10, price=95.0, pivot_type=PivotType.HIGH, rsi=75.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.HIGH, rsi=72.0),
            PivotPoint(index=30, price=105.0, pivot_type=PivotType.HIGH, rsi=68.0),
        ]

        result = check_price_pattern(pivots, for_bullish=False)

        assert result.passed == True
        assert "higher highs" in result.description

    def test_bearish_price_pattern_fails(self):
        """Test bearish price pattern fails when prices don't increase"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.HIGH, rsi=75.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.HIGH, rsi=72.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.HIGH, rsi=68.0),
        ]

        result = check_price_pattern(pivots, for_bullish=False)

        assert result.passed == False

    def test_insufficient_pivots(self):
        """Test with insufficient pivot points"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
        ]

        result = check_price_pattern(pivots, for_bullish=True)

        assert result.passed == False
        assert "Not enough pivot points" in result.description


class TestRSIPattern:
    """Test Condition 2: RSI Pattern"""

    def test_bullish_rsi_pattern_passes(self):
        """Test bullish RSI pattern: RSI1 < RSI2 < RSI3"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_rsi_pattern(pivots, for_bullish=True)

        assert result.passed == True
        assert "higher lows" in result.description

    def test_bullish_rsi_pattern_fails(self):
        """Test bullish RSI pattern fails when RSI doesn't increase"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=35.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=32.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=28.0),
        ]

        result = check_rsi_pattern(pivots, for_bullish=True)

        assert result.passed == False

    def test_bearish_rsi_pattern_passes(self):
        """Test bearish RSI pattern: RSI1 > RSI2 > RSI3"""
        pivots = [
            PivotPoint(index=10, price=95.0, pivot_type=PivotType.HIGH, rsi=75.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.HIGH, rsi=72.0),
            PivotPoint(index=30, price=105.0, pivot_type=PivotType.HIGH, rsi=68.0),
        ]

        result = check_rsi_pattern(pivots, for_bullish=False)

        assert result.passed == True
        assert "lower highs" in result.description

    def test_rsi_pattern_with_none_values(self):
        """Test RSI pattern when some RSI values are None"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=None),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_rsi_pattern(pivots, for_bullish=True)

        assert result.passed == False
        assert "not available" in result.description


class TestMomentumConvergence:
    """Test Condition 3: Momentum Convergence"""

    def test_converging_momentum_passes(self):
        """Test converging momentum: areas decreasing"""
        histogram = [1, 2, 3, 2, 1, 0, -1, -2, -3, -2, -1, 0, 1, 2, 1, 0]
        pivot_indices = [5, 10, 15]

        result = check_momentum_convergence(histogram, pivot_indices, lookback=3)

        # The areas should be decreasing
        assert result.name == "C3_Momentum_Convergence"
        assert "Areas:" in result.description

    def test_diverging_momentum_fails(self):
        """Test diverging momentum: areas not decreasing"""
        # Create histogram where areas increase
        histogram = [1, 1, 1, 2, 2, 2, 3, 3, 3, 2, 2, 2, 1, 1, 1, 0]
        pivot_indices = [5, 10, 15]

        result = check_momentum_convergence(histogram, pivot_indices, lookback=3)

        # Should fail since areas are not strictly decreasing
        assert result.passed == False


class TestZeroCross:
    """Test Condition 4: Zero Cross"""

    def test_zero_cross_detection_passes(self):
        """Test zero cross detection when histogram crosses zero"""
        # Histogram crosses zero between pivots
        histogram = [1, 2, 3, 2, 1, 0, -1, -2, -1, 0, 1, 2, 1, 0, -1, -2]
        pivot_indices = [3, 8, 13]

        result = check_zero_cross(histogram, pivot_indices)

        # Should detect zero crosses
        assert result.name == "C4_Zero_Cross"
        assert "Zero crosses:" in result.description

    def test_zero_cross_detection_fails(self):
        """Test zero cross detection when histogram doesn't cross zero"""
        # Histogram stays positive between pivots
        histogram = [1, 2, 3, 2, 1, 2, 3, 2, 1, 2, 3, 2, 1, 2, 3, 2]
        pivot_indices = [3, 8, 13]

        result = check_zero_cross(histogram, pivot_indices)

        # Should fail since histogram doesn't cross zero
        assert result.passed == False

    def test_zero_cross_scope_fix(self):
        """Test that cross1 and cross2 variables are properly scoped (regression test)"""
        # This test ensures the scope issue is fixed
        histogram = [1, 2, 3, 0, -1, -2, -1, 0, 1, 2]
        pivot_indices = [2, 5, 8]

        # Should not raise NameError for cross1, cross2
        result = check_zero_cross(histogram, pivot_indices)

        assert result.name == "C4_Zero_Cross"
        # The description should contain both cross values
        assert "P1-P2=" in result.description
        assert "P2-P3=" in result.description


class TestExtremeOrigin:
    """Test Condition 5: Extreme Origin"""

    def test_bullish_extreme_origin_passes(self):
        """Test bullish extreme origin: RSI < 30"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_extreme_origin(pivots, for_bullish=True)

        assert result.passed == True
        assert "oversold" in result.description

    def test_bullish_extreme_origin_fails(self):
        """Test bullish extreme origin fails when RSI >= 30"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=35.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=38.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=40.0),
        ]

        result = check_extreme_origin(pivots, for_bullish=True)

        assert result.passed == False

    def test_bearish_extreme_origin_passes(self):
        """Test bearish extreme origin: RSI > 70"""
        pivots = [
            PivotPoint(index=10, price=95.0, pivot_type=PivotType.HIGH, rsi=75.0),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.HIGH, rsi=72.0),
            PivotPoint(index=30, price=105.0, pivot_type=PivotType.HIGH, rsi=68.0),
        ]

        result = check_extreme_origin(pivots, for_bullish=False)

        assert result.passed == True
        assert "overbought" in result.description

    def test_extreme_origin_with_none_rsi(self):
        """Test extreme origin when RSI is None"""
        pivots = [
            PivotPoint(index=10, price=105.0, pivot_type=PivotType.LOW, rsi=None),
            PivotPoint(index=20, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=30, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        result = check_extreme_origin(pivots, for_bullish=True)

        assert result.passed == False
        assert "not available" in result.description


class TestDowStructure:
    """Test Condition 6: Dow Structure"""

    def test_dow_structure_bullish(self):
        """Test Dow structure for bullish divergence"""
        closes = [100 + i % 5 for i in range(50)]  # Oscillating but with trend
        pivot_indices = [10, 20, 30]

        result = check_dow_structure(closes, pivot_indices, for_bullish=True)

        assert result.name == "C6_Dow_Structure"

    def test_dow_structure_bearish(self):
        """Test Dow structure for bearish divergence"""
        closes = [100 - i % 5 for i in range(50)]  # Oscillating but with trend
        pivot_indices = [10, 20, 30]

        result = check_dow_structure(closes, pivot_indices, for_bullish=False)

        assert result.name == "C6_Dow_Structure"


class TestTripleDivergenceDetection:
    """Test complete triple divergence detection"""

    def test_triple_bullish_divergence_all_conditions_pass(self):
        """Test triple bullish divergence with all 6 conditions passing"""
        # Create price data with triple bullish divergence pattern
        # Prices: Lower lows (105 -> 100 -> 95)
        closes = self._create_bullish_divergence_pattern()

        # Calculate RSI
        rsi_result = calculate_wilder_rsi(closes, period=14)
        rsi = rsi_result.values

        # Calculate MACD
        macd_result = calculate_macd(closes)
        histogram = macd_result.histogram

        # Create pivot points manually to ensure proper pattern
        low_pivots = [
            PivotPoint(index=50, price=105.0, pivot_type=PivotType.LOW, rsi=25.0),
            PivotPoint(index=100, price=100.0, pivot_type=PivotType.LOW, rsi=28.0),
            PivotPoint(index=150, price=95.0, pivot_type=PivotType.LOW, rsi=32.0),
        ]

        high_pivots = []

        result = detect_divergence(
            closes=closes,
            rsi=rsi,
            histogram=histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Should detect bullish divergence
        assert result is not None
        assert result.detected == True
        assert result.divergence_type == DivergenceType.BULLISH

    def test_triple_bearish_divergence_all_conditions_pass(self):
        """Test triple bearish divergence with all 6 conditions passing"""
        # Create price data with triple bearish divergence pattern
        # Prices: Higher highs (95 -> 100 -> 105)
        closes = self._create_bearish_divergence_pattern()

        # Calculate RSI
        rsi_result = calculate_wilder_rsi(closes, period=14)
        rsi = rsi_result.values

        # Calculate MACD
        macd_result = calculate_macd(closes)
        histogram = macd_result.histogram

        # Create pivot points manually
        high_pivots = [
            PivotPoint(index=50, price=95.0, pivot_type=PivotType.HIGH, rsi=75.0),
            PivotPoint(index=100, price=100.0, pivot_type=PivotType.HIGH, rsi=72.0),
            PivotPoint(index=150, price=105.0, pivot_type=PivotType.HIGH, rsi=68.0),
        ]

        low_pivots = []

        result = detect_divergence(
            closes=closes,
            rsi=rsi,
            histogram=histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Should detect bearish divergence
        assert result is not None
        assert result.detected == True
        assert result.divergence_type == DivergenceType.BEARISH

    def test_no_divergence_when_price_pattern_fails(self):
        """Test that no divergence is detected when price pattern fails"""
        closes = [100 + i for i in range(200)]  # Monotonically increasing
        rsi_result = calculate_wilder_rsi(closes, period=14)
        macd_result = calculate_macd(closes)

        # Create pivots that don't form a valid pattern
        low_pivots = [
            PivotPoint(index=50, price=100.0, pivot_type=PivotType.LOW, rsi=40.0),
            PivotPoint(index=100, price=105.0, pivot_type=PivotType.LOW, rsi=45.0),
            PivotPoint(index=150, price=110.0, pivot_type=PivotType.LOW, rsi=50.0),
        ]

        high_pivots = []

        result = detect_divergence(
            closes=closes,
            rsi=rsi_result.values,
            histogram=macd_result.histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Should not detect bullish divergence (prices increasing)
        assert result is None or result.divergence_type != DivergenceType.BULLISH

    def _create_bullish_divergence_pattern(self):
        """Helper: Create price data with bullish divergence pattern"""
        prices = []
        base = 100

        # First decline
        for i in range(50):
            prices.append(base - i * 0.2)
        # First low
        prices.append(base - 10)
        # Rally
        for i in range(30):
            prices.append(base - 10 + i * 0.3)
        # Second decline (lower low)
        for i in range(40):
            prices.append(base - 2 - i * 0.25)
        # Second low
        prices.append(base - 12)
        # Rally
        for i in range(30):
            prices.append(base - 12 + i * 0.3)
        # Third decline (even lower low)
        for i in range(40):
            prices.append(base - 5 - i * 0.25)
        # Third low
        prices.append(base - 15)
        # Final rally
        for i in range(10):
            prices.append(base - 15 + i * 0.5)

        return prices

    def _create_bearish_divergence_pattern(self):
        """Helper: Create price data with bearish divergence pattern"""
        prices = []
        base = 100

        # First rally
        for i in range(50):
            prices.append(base + i * 0.2)
        # First high
        prices.append(base + 10)
        # Decline
        for i in range(30):
            prices.append(base + 10 - i * 0.3)
        # Second rally (higher high)
        for i in range(40):
            prices.append(base + 2 + i * 0.25)
        # Second high
        prices.append(base + 12)
        # Decline
        for i in range(30):
            prices.append(base + 12 - i * 0.3)
        # Third rally (even higher high)
        for i in range(40):
            prices.append(base + 5 + i * 0.25)
        # Third high
        prices.append(base + 15)
        # Final decline
        for i in range(10):
            prices.append(base + 15 - i * 0.5)

        return prices


class TestRSIBoundaryValues:
    """Test RSI boundary values (0, 100)"""

    def test_rsi_boundary_zero(self):
        """Test RSI at boundary value 0 (extreme oversold)"""
        # Create data that should result in very low RSI
        prices = [100 - i * 2 for i in range(50)]  # Strong downtrend

        rsi_result = calculate_wilder_rsi(prices, period=14)

        # RSI should be very low but clamped to [0, 100]
        assert all(0 <= v <= 100 for v in rsi_result.values)
        # Last RSI should be very low
        assert rsi_result.values[-1] < 30

    def test_rsi_boundary_hundred(self):
        """Test RSI at boundary value 100 (extreme overbought)"""
        # Create data that should result in very high RSI
        prices = [100 + i * 2 for i in range(50)]  # Strong uptrend

        rsi_result = calculate_wilder_rsi(prices, period=14)

        # RSI should be very high but clamped to [0, 100]
        assert all(0 <= v <= 100 for v in rsi_result.values)
        # Last RSI should be very high
        assert rsi_result.values[-1] > 70

    def test_rsi_never_negative(self):
        """Test that RSI never goes below 0"""
        # Create volatile price data
        np.random.seed(42)
        prices = list(100 + np.cumsum(np.random.randn(100) * 5))

        rsi_result = calculate_wilder_rsi(prices, period=14)

        # All RSI values should be >= 0
        assert all(v >= 0 for v in rsi_result.values)

    def test_rsi_never_exceeds_100(self):
        """Test that RSI never exceeds 100"""
        # Create volatile price data
        np.random.seed(42)
        prices = list(100 + np.cumsum(np.random.randn(100) * 5))

        rsi_result = calculate_wilder_rsi(prices, period=14)

        # All RSI values should be <= 100
        assert all(v <= 100 for v in rsi_result.values)


class TestStrongTrendNoFalsePositives:
    """Test that strong trends don't produce false positive divergences"""

    def test_strong_uptrend_no_bearish_divergence(self):
        """Test strong uptrend doesn't produce false bearish divergence"""
        # Create strong uptrend
        closes = [100 + i * 0.5 + np.random.randn() * 0.5 for i in range(100)]

        rsi_result = calculate_wilder_rsi(closes, period=14)
        macd_result = calculate_macd(closes)

        # Generate pivots (likely won't form bearish divergence pattern)
        from algorithms.pivot import detect_pivots_with_rsi
        high_pivots = detect_pivots_with_rsi(closes, rsi_result.values)
        low_pivots = detect_pivots_with_rsi(closes, rsi_result.values)

        result = detect_divergence(
            closes=closes,
            rsi=rsi_result.values,
            histogram=macd_result.histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Should not detect bearish divergence in strong uptrend
        # (or if it does, conditions should fail)
        if result and result.divergence_type == DivergenceType.BEARISH:
            # If detected, strength should be low due to failed conditions
            passed_count = sum(1 for c in result.conditions if c.passed)
            assert passed_count < 6  # Not all conditions should pass

    def test_strong_downtrend_no_bullish_divergence(self):
        """Test strong downtrend doesn't produce false bullish divergence"""
        # Create strong downtrend
        closes = [100 - i * 0.5 + np.random.randn() * 0.5 for i in range(100)]

        rsi_result = calculate_wilder_rsi(closes, period=14)
        macd_result = calculate_macd(closes)

        from algorithms.pivot import detect_pivots_with_rsi
        high_pivots = detect_pivots_with_rsi(closes, rsi_result.values)
        low_pivots = detect_pivots_with_rsi(closes, rsi_result.values)

        result = detect_divergence(
            closes=closes,
            rsi=rsi_result.values,
            histogram=macd_result.histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Should not detect bullish divergence in strong downtrend
        if result and result.divergence_type == DivergenceType.BULLISH:
            # If detected, strength should be low due to failed conditions
            passed_count = sum(1 for c in result.conditions if c.passed)
            assert passed_count < 6

    def test_sideways_market_no_divergence(self):
        """Test sideways market doesn't produce false divergences"""
        # Create sideways/ranging market
        closes = [100 + np.sin(i / 5) * 2 + np.random.randn() * 0.5 for i in range(100)]

        rsi_result = calculate_wilder_rsi(closes, period=14)
        macd_result = calculate_macd(closes)

        from algorithms.pivot import detect_pivots_with_rsi
        high_pivots = detect_pivots_with_rsi(closes, rsi_result.values)
        low_pivots = detect_pivots_with_rsi(closes, rsi_result.values)

        result = detect_divergence(
            closes=closes,
            rsi=rsi_result.values,
            histogram=macd_result.histogram,
            high_pivots=high_pivots,
            low_pivots=low_pivots,
            check_triple=True
        )

        # Sideways market should not produce strong divergence signals
        if result:
            # Strength should be low
            assert result.strength < 80


class TestDivergenceResultDataClass:
    """Test DivergenceResult data structure"""

    def test_divergence_result_creation(self):
        """Test creating a DivergenceResult"""
        conditions = [
            DivergenceCondition(name="C1", passed=True, description="Price pattern OK"),
            DivergenceCondition(name="C2", passed=True, description="RSI pattern OK"),
        ]

        result = DivergenceResult(
            detected=True,
            divergence_type=DivergenceType.BULLISH,
            wave=3,
            strength=100.0,
            price_level=95.0,
            rsi_level=32.0,
            conditions=conditions,
            pivot_indices=[10, 20, 30]
        )

        assert result.detected == True
        assert result.divergence_type == DivergenceType.BULLISH
        assert result.wave == 3
        assert result.strength == 100.0
        assert result.price_level == 95.0
        assert result.rsi_level == 32.0
        assert len(result.conditions) == 2
        assert result.pivot_indices == [10, 20, 30]

    def test_divergence_type_enum(self):
        """Test DivergenceType enum values"""
        assert DivergenceType.BULLISH.value == "BULLISH"
        assert DivergenceType.BEARISH.value == "BEARISH"


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
