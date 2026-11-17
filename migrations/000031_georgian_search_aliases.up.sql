CREATE FUNCTION pg_temp.translit_ka(src text, cyr boolean) RETURNS text
LANGUAGE plpgsql IMMUTABLE STRICT AS $$
DECLARE
    out text := '';
    ch text;
    mapped text;
    word_start boolean := true;
    i int;
BEGIN
    FOR i IN 1..char_length(src) LOOP
        ch := substr(src, i, 1);
        mapped := CASE ch
            WHEN 'ა' THEN CASE WHEN cyr THEN 'а' ELSE 'a' END
            WHEN 'ბ' THEN CASE WHEN cyr THEN 'б' ELSE 'b' END
            WHEN 'გ' THEN CASE WHEN cyr THEN 'г' ELSE 'g' END
            WHEN 'დ' THEN CASE WHEN cyr THEN 'д' ELSE 'd' END
            WHEN 'ე' THEN CASE WHEN cyr THEN 'е' ELSE 'e' END
            WHEN 'ვ' THEN CASE WHEN cyr THEN 'в' ELSE 'v' END
            WHEN 'ზ' THEN CASE WHEN cyr THEN 'з' ELSE 'z' END
            WHEN 'თ' THEN CASE WHEN cyr THEN 'т' ELSE 't' END
            WHEN 'ი' THEN CASE WHEN cyr THEN 'и' ELSE 'i' END
            WHEN 'კ' THEN CASE WHEN cyr THEN 'к' ELSE 'k' END
            WHEN 'ლ' THEN CASE WHEN cyr THEN 'л' ELSE 'l' END
            WHEN 'მ' THEN CASE WHEN cyr THEN 'м' ELSE 'm' END
            WHEN 'ნ' THEN CASE WHEN cyr THEN 'н' ELSE 'n' END
            WHEN 'ო' THEN CASE WHEN cyr THEN 'о' ELSE 'o' END
            WHEN 'პ' THEN CASE WHEN cyr THEN 'п' ELSE 'p' END
            WHEN 'ჟ' THEN CASE WHEN cyr THEN 'ж' ELSE 'zh' END
            WHEN 'რ' THEN CASE WHEN cyr THEN 'р' ELSE 'r' END
            WHEN 'ს' THEN CASE WHEN cyr THEN 'с' ELSE 's' END
            WHEN 'ტ' THEN CASE WHEN cyr THEN 'т' ELSE 't' END
            WHEN 'უ' THEN CASE WHEN cyr THEN 'у' ELSE 'u' END
            WHEN 'ფ' THEN CASE WHEN cyr THEN 'п' ELSE 'p' END
            WHEN 'ქ' THEN CASE WHEN cyr THEN 'к' ELSE 'k' END
            WHEN 'ღ' THEN CASE WHEN cyr THEN 'г' ELSE 'gh' END
            WHEN 'ყ' THEN CASE WHEN cyr THEN 'к' ELSE 'q' END
            WHEN 'შ' THEN CASE WHEN cyr THEN 'ш' ELSE 'sh' END
            WHEN 'ჩ' THEN CASE WHEN cyr THEN 'ч' ELSE 'ch' END
            WHEN 'ც' THEN CASE WHEN cyr THEN 'ц' ELSE 'ts' END
            WHEN 'ძ' THEN CASE WHEN cyr THEN 'дз' ELSE 'dz' END
            WHEN 'წ' THEN CASE WHEN cyr THEN 'ц' ELSE 'ts' END
            WHEN 'ჭ' THEN CASE WHEN cyr THEN 'ч' ELSE 'ch' END
            WHEN 'ხ' THEN CASE WHEN cyr THEN 'х' ELSE 'kh' END
            WHEN 'ჯ' THEN CASE WHEN cyr THEN 'дж' ELSE 'j' END
            WHEN 'ჰ' THEN CASE WHEN cyr THEN 'х' ELSE 'h' END
            ELSE NULL
        END;
        IF mapped IS NULL THEN
            out := out || ch;
            word_start := ch !~ '^[[:alnum:]ა-ჰ]$';
        ELSE
            IF word_start THEN
                out := out || upper(left(mapped, 1)) || substr(mapped, 2);
                word_start := false;
            ELSE
                out := out || mapped;
            END IF;
        END IF;
    END LOOP;
    RETURN trim(regexp_replace(out, '\s+', ' ', 'g'));
END;
$$;

CREATE FUNCTION pg_temp.append_ka_aliases(item_name text, cur_aliases text[]) RETURNS text[]
LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE
    res text[] := '{}';
    seen text[] := '{}';
    sources text[] := '{}';
    a text;
    norm text;
    cand text;
    cyr boolean;
BEGIN
    norm := trim(regexp_replace(coalesce(item_name, ''), '\s+', ' ', 'g'));
    IF norm <> '' THEN
        seen := array_append(seen, lower(norm));
        IF norm ~ '[ა-ჰ]' THEN
            sources := array_append(sources, norm);
        END IF;
    END IF;
    FOR a IN SELECT unnest(coalesce(cur_aliases, '{}')) LOOP
        norm := trim(regexp_replace(coalesce(a, ''), '\s+', ' ', 'g'));
        IF norm = '' THEN
            CONTINUE;
        END IF;
        IF NOT (lower(norm) = ANY(seen)) THEN
            res := array_append(res, norm);
            seen := array_append(seen, lower(norm));
        END IF;
        IF norm ~ '[ა-ჰ]' THEN
            sources := array_append(sources, norm);
        END IF;
    END LOOP;
    FOREACH a IN ARRAY sources LOOP
        FOREACH cyr IN ARRAY ARRAY[false, true] LOOP
            cand := trim(regexp_replace(pg_temp.translit_ka(a, cyr), '\s+', ' ', 'g'));
            IF cand <> '' AND char_length(cand) <= 100 AND NOT (lower(cand) = ANY(seen)) THEN
                res := array_append(res, cand);
                seen := array_append(seen, lower(cand));
            END IF;
        END LOOP;
    END LOOP;
    RETURN res;
END;
$$;

UPDATE places
SET osm_aliases = pg_temp.append_ka_aliases(name, osm_aliases)
WHERE name ~ '[ა-ჰ]'
   OR EXISTS (SELECT 1 FROM unnest(coalesce(osm_aliases, '{}')) a WHERE a ~ '[ა-ჰ]');

UPDATE cities
SET osm_aliases = pg_temp.append_ka_aliases(name, osm_aliases)
WHERE name ~ '[ა-ჰ]'
   OR EXISTS (SELECT 1 FROM unnest(coalesce(osm_aliases, '{}')) a WHERE a ~ '[ა-ჰ]');

DROP FUNCTION pg_temp.append_ka_aliases(text, text[]);
DROP FUNCTION pg_temp.translit_ka(text, boolean);
