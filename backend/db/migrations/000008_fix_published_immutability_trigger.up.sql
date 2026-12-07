CREATE OR REPLACE FUNCTION courverse_reject_published_version_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    old_version_id uuid;
    new_version_id uuid;
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF TG_TABLE_NAME = 'course_versions' THEN
            IF NEW.published_at IS NOT NULL THEN
                RAISE EXCEPTION
                    'published course versions must be created through the publish workflow';
            END IF;
        END IF;
    END IF;

    IF TG_OP IN ('UPDATE', 'DELETE') THEN
        IF TG_TABLE_NAME = 'course_versions' THEN
            old_version_id := OLD.id;
        ELSIF TG_TABLE_NAME = 'course_modules' THEN
            old_version_id := OLD.course_version_id;
        ELSIF TG_TABLE_NAME = 'lessons' THEN
            SELECT m.course_version_id
            INTO old_version_id
            FROM course_modules m
            WHERE m.id = OLD.module_id;
        ELSIF TG_TABLE_NAME = 'lesson_versions' THEN
            SELECT m.course_version_id
            INTO old_version_id
            FROM lessons l
            JOIN course_modules m ON m.id = l.module_id
            WHERE l.id = OLD.lesson_id;
        ELSIF TG_TABLE_NAME = 'lesson_resources' THEN
            SELECT m.course_version_id
            INTO old_version_id
            FROM lesson_versions lv
            JOIN lessons l ON l.id = lv.lesson_id
            JOIN course_modules m ON m.id = l.module_id
            WHERE lv.id = OLD.lesson_version_id;
        END IF;
    END IF;

    IF TG_OP IN ('INSERT', 'UPDATE') THEN
        IF TG_TABLE_NAME = 'course_versions' THEN
            new_version_id := NEW.id;
        ELSIF TG_TABLE_NAME = 'course_modules' THEN
            new_version_id := NEW.course_version_id;
        ELSIF TG_TABLE_NAME = 'lessons' THEN
            SELECT m.course_version_id
            INTO new_version_id
            FROM course_modules m
            WHERE m.id = NEW.module_id;
        ELSIF TG_TABLE_NAME = 'lesson_versions' THEN
            SELECT m.course_version_id
            INTO new_version_id
            FROM lessons l
            JOIN course_modules m ON m.id = l.module_id
            WHERE l.id = NEW.lesson_id;
        ELSIF TG_TABLE_NAME = 'lesson_resources' THEN
            SELECT m.course_version_id
            INTO new_version_id
            FROM lesson_versions lv
            JOIN lessons l ON l.id = lv.lesson_id
            JOIN course_modules m ON m.id = l.module_id
            WHERE lv.id = NEW.lesson_version_id;
        END IF;
    END IF;

    IF (
        old_version_id IS NOT NULL
        AND EXISTS (
            SELECT 1 FROM course_versions cv
            WHERE cv.id = old_version_id AND cv.published_at IS NOT NULL
        )
    ) OR (
        new_version_id IS NOT NULL
        AND EXISTS (
            SELECT 1 FROM course_versions cv
            WHERE cv.id = new_version_id AND cv.published_at IS NOT NULL
        )
    ) THEN
        RAISE EXCEPTION
            'published course content is immutable; create a new draft version'
            USING ERRCODE = '55000';
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$;
