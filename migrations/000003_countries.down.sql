DELETE FROM countries WHERE code NOT IN (SELECT country_code FROM cities);
