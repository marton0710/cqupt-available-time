DO $$
DECLARE
    pk_name text;
    pk_fields text[];
BEGIN
    CREATE TABLE IF NOT EXISTS student_curriculum_cache (
        student_id varchar(10) NOT NULL,
        academic_year varchar(9) NOT NULL,
        semester smallint NOT NULL,
        student_name text NOT NULL,
        kebiao_html text,
        kebiao_fetched_at timestamptz,
        ksap_html text,
        ksap_fetched_at timestamptz,
        ksapbk_html text,
        ksapbk_fetched_at timestamptz,
        next_kebiao_html text,
        next_kebiao_fetched_at timestamptz,
        updated_at timestamptz NOT NULL DEFAULT now(),
        PRIMARY KEY (student_id, academic_year, semester)
    );

    SELECT c.conname, array_agg(a.attname::text ORDER BY k.ord)
      INTO pk_name, pk_fields
      FROM pg_constraint c
      CROSS JOIN LATERAL unnest(c.conkey) WITH ORDINALITY k(num, ord)
      JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.num
     WHERE c.conrelid = 'student_curriculum_cache'::regclass AND c.contype = 'p'
     GROUP BY c.conname;

    IF pk_fields = ARRAY['student_id', 'academic_year', 'semester'] THEN
        RETURN;
    END IF;
    IF pk_fields IS DISTINCT FROM ARRAY['student_id'] THEN
        RAISE EXCEPTION 'Unexpected student_curriculum_cache primary key';
    END IF;

    -- 只迁移旧版单主键表。保留尚无学期信息的行，沿用原服务的占位学期。
    ALTER TABLE student_curriculum_cache
        ADD COLUMN IF NOT EXISTS academic_year varchar(9),
        ADD COLUMN IF NOT EXISTS semester smallint,
        ADD COLUMN IF NOT EXISTS next_kebiao_html text,
        ADD COLUMN IF NOT EXISTS next_kebiao_fetched_at timestamptz;
    UPDATE student_curriculum_cache
       SET academic_year = COALESCE(academic_year, '0000-0000'),
           semester = COALESCE(semester, 0)
     WHERE academic_year IS NULL OR semester IS NULL;
    EXECUTE format('ALTER TABLE student_curriculum_cache DROP CONSTRAINT %I', pk_name);
    ALTER TABLE student_curriculum_cache ADD PRIMARY KEY (student_id, academic_year, semester);
END $$;
