-- Songless renamed its main category "All" to "Top Hits" (puzzle #475 shares it so):
-- keep past results on the same board as new ones.
-- OR IGNORE: a player with both names for one puzzle keeps the "All" row, not a failed start.
UPDATE OR IGNORE results SET variant = 'Top Hits' WHERE game = 'songless' AND variant = 'All';
