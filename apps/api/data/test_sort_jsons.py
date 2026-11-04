import unittest

from sort_jsons import sort_draws


class SortDrawsTest(unittest.TestCase):
    def test_sorts_dates_across_year_boundaries(self):
        draws = [
            {"fecha": "30-dic", "sorteo": 104},
            {"fecha": "6-ene", "sorteo": 2},
            {"fecha": "2-ene", "sorteo": 1},
            {"fecha": "3-ene-2026", "sorteo": 105},
        ]

        result = sort_draws(draws, 2025)

        self.assertEqual([104, 1, 2, 105], [draw["sorteo"] for draw in result])


if __name__ == "__main__":
    unittest.main()
