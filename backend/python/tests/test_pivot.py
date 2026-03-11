"""Tests for Pivot detection"""

import pytest
from algorithms.pivot import (
    detect_pivots,
    PivotPoint,
    PivotType,
)


class TestPivotDetection:
    """Test pivot point detection"""

    def test_detect_high_pivot(self):
        """Test detection of a high pivot"""
        # Create a simple pattern with a clear high pivot
        closes = [100, 101, 102, 103, 104, 105, 104, 103, 102, 101, 100]
        #                     ^-- pivot should be here (index 5)
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        # Should detect at least one high pivot
        high_pivots = [p for p in pivots if p.pivot_type == PivotType.HIGH]
        assert len(high_pivots) > 0
        
    def test_detect_low_pivot(self):
        """Test detection of a low pivot"""
        # Create a simple pattern with a clear low pivot
        closes = [105, 104, 103, 102, 101, 100, 101, 102, 103, 104, 105]
        #                     ^-- pivot should be here (index 5)
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        # Should detect at least one low pivot
        low_pivots = [p for p in pivots if p.pivot_type == PivotType.LOW]
        assert len(low_pivots) > 0

    def test_insufficient_data_returns_empty(self):
        """Test that insufficient data returns empty list"""
        closes = [100, 101, 102, 103]  # Only 4 prices, need at least 5
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        assert pivots == []

    def test_pivots_are_confirmed(self):
        """Test that all detected pivots are confirmed"""
        closes = [100 + i % 10 for i in range(30)]
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        for pivot in pivots:
            assert pivot.confirmed == True

    def test_pivot_indices_in_range(self):
        """Test that pivot indices are within data range"""
        closes = [100 + (i % 5) for i in range(30)]
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        for pivot in pivots:
            assert 0 <= pivot.index < len(closes)

    def test_multiple_pivots(self):
        """Test detection of multiple pivots in oscillating data"""
        # Create oscillating pattern
        closes = []
        for i in range(3):
            # Create wave up then down
            closes.extend([100 + j for j in range(10)])
            closes.extend([109 - j for j in range(10)])
        
        pivots = detect_pivots(closes, window=5, confirm_bars=2)
        
        # Should detect multiple pivots
        assert len(pivots) > 1
        
        # Should have both high and low pivots
        high_pivots = [p for p in pivots if p.pivot_type == PivotType.HIGH]
        low_pivots = [p for p in pivots if p.pivot_type == PivotType.LOW]
        assert len(high_pivots) > 0
        assert len(low_pivots) > 0


class TestPivotPoint:
    """Test PivotPoint dataclass"""

    def test_pivot_point_creation(self):
        """Test creating a pivot point"""
        pivot = PivotPoint(
            index=10,
            price=105.0,
            pivot_type=PivotType.HIGH,
            rsi=70.5,
            confirmed=True
        )
        
        assert pivot.index == 10
        assert pivot.price == 105.0
        assert pivot.pivot_type == PivotType.HIGH
        assert pivot.rsi == 70.5
        assert pivot.confirmed == True

    def test_pivot_type_enum(self):
        """Test PivotType enum values"""
        assert PivotType.HIGH.value == "HIGH"
        assert PivotType.LOW.value == "LOW"


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
