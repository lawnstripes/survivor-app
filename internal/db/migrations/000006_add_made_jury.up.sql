ALTER TABLE contestants ADD COLUMN made_jury BOOLEAN NOT NULL DEFAULT 0;

-- Backfill jury members for completed seasons 44-50 (actual jurors; FTC finalists are tracked via elimination_episode <= 0).
UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 44)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Matt Blankinship',
    'Brandon Cottom',
    'Kane Fritzler',
    'Frannie Marin',
    'Danny Massa',
    'Jaime Lynn Ruiz',
    'Lauren Harpe',
    'Carson Garrett'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 45)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Kaleb Gebrewold',
    'Kellie Nalbandian',
    'Kendra McQuarrie',
    'Bruce Perreault',
    'Emily Flippen',
    'Drew Basile',
    'Julie Alley',
    'Katurah Topps'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 46)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Soda Thompson',
    'Tevin Davis',
    'Hunter McKnight',
    'Tiffany Nicole Ervin',
    'Venus Vafa',
    'Q Burdette',
    'Maria Shrime Gonzalez',
    'Liz Wilcox'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 47)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Sierra Wright',
    'Solomon Yi',
    'Gabe Ortis',
    'Kyle Ostwald',
    'Caroline Vidmar',
    'Andy Rueda',
    'Genevieve Mushaluk',
    'Teeny Chirichillo'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 48)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Cedrek McFadden',
    'Chrissy Sarnowsky',
    'David Kinne',
    'Star Toomey',
    'Mary Zheng',
    'Shauhin Davari',
    'Kamilla Karthigesu',
    'Mitch Guerra'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 49)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Nate Moore',
    'Michelle Chukwujekwu',
    'Alex More',
    'Jawan Pitts',
    'Sophi Balerdi',
    'Steven Ramm',
    'Rizo Velovic',
    'Kristina Mills'
  );

UPDATE contestants
SET made_jury = 1
WHERE season_id IN (SELECT id FROM seasons WHERE season = 50)
  AND REPLACE(TRIM(name), '  ', ' ') IN (
    'Dee Valladares',
    'Benjamin Wade',
    'Chrissy Hoffbeck',
    'Christian Hubicki',
    'Stephenie LaGrossa',
    'Emily Flippen',
    'Ozzy Lusth',
    'Cirie Fields',
    'Rick Devins',
    'Rizo Velovic',
    'Tiffany Ervin'
  );
