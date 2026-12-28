/*
    Author github.com/7om3k

    SQL styleguide for Postgres 19
    NOTE: The main goal of the database design is data integrity. There is effort ongoing to protect data as much possible from insertion of invalid values or from automatically created/updated column values being overridden by insert or update.

    Database should be configured to UTC timezone.

    Table and column naming pattern (snake_case):
        CREATE TABLE some_table_name(
            some_table_column_name ...
        );

    Pattern for primary key definition:
        CREATE TABLE some_table_name(
            id SERIAL,
            ...
            PRIMARY KEY(id)
        );

    Pattern for string-based logical key:
        CREATE TABLE some_table_name(
            ...
            first_name VARCHAR(64) UNIQUE
            ...
        );

    Primary key - Internal to database. The id column name is reserved for primary keys only.
    Logical key - What world uses to find particular row like lookup for user by email address, or track data by track name.
    Foreign key - Name convention is foreign_table_name_id like user_id, track_id, etc.
    In conjunction tables primary key can be composed of multiple foreign keys, id column is not necessary for primary key definition.

    Constraints are attached to a particular column (it's called column constraint),
    however when constrains involves multiple columns it appears as separate item (called table constraint) at the end of the column list.
    Moreover, constraints should be named for clarified error messages and to refer to the constraint when you need to change it

    For example:
        CREATE table product(
            ...
            price numeric NOT NULL CONSTRAINT positive_price CHECK (price > 0),
            discounted_price numeric NOT NULL CONSTRAINT positive_discounted_price CHECK (discounted_price > 0),
            ...
            CONSTRAINT valid_discount CHECK (price > discounted_price)
        );

    Note that check constraint is satisfied if the check expression evaluates to true or the null value. Expression evaluate to the null value if any operand is null.
    It means that null values will not be prevented in the constrained columns. A NOT NULL constraint should be used to prevent it.

    When inserting data, always list the column names.
*/

CREATE TABLE app_user (
    id SERIAL,
    username VARCHAR(64) UNIQUE,
    email VARCHAR(128) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(id)
);

/*
    The link table is just to avoid duplicates of link urls.
    However, note that the link table is sort of doubtful, since one could allow for duplicates of link urls in user_link tables and so avoid costly JOIN operations.
    Because of above-mentioned consideration it's possible that the link table will be removed in the future releases.
    The url column becomes logical key in the table with UNIQUE keyword.
 */
CREATE TABLE link (
    id SERIAL,
    url VARCHAR(2048) UNIQUE,
    PRIMARY KEY(id)
);

/*
    Remove all user links on account deletion.
 */
CREATE TABLE user_link (
    id SERIAL,
    name VARCHAR(64) NOT NULL,
    description VARCHAR(256),
    user_id INTEGER NOT NULL REFERENCES app_user(id) ON DELETE CASCADE,
    link_id INTEGER NOT NULL REFERENCES link(id) ON DELETE CASCADE,
    PRIMARY KEY(id),
    UNIQUE(user_id, link_id)
);

/*
    Remove link sharing on user account deletion.
    Remove link sharing on user target account deletion.
    Remove link sharing on link deletion by the user that shared the link to target user and target user has not store it as its own under some name and possible description.
 */
CREATE TABLE shared_link (
    user_id INTEGER REFERENCES app_user(id) ON DELETE CASCADE,
    target_user_id INTEGER REFERENCES app_user(id) ON DELETE CASCADE,
    link_id INTEGER REFERENCES link(id) ON DELETE CASCADE,
    PRIMARY KEY(user_id, target_user_id, link_id)
);

/*
    TODO: To look for better solution in Postgres 19 documentation for automatic update of modification date.
 */
CREATE OR REPLACE FUNCTION update_modification_date_column_on_user_row_update()
    RETURNS TRIGGER AS $$
    BEGIN
        NEW.updated_at = NOW();
        RETURN NEW;
    END;
    $$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_modification_date_column_on_user_row_update
    BEFORE UPDATE ON app_user
    FOR EACH ROW
    EXECUTE PROCEDURE update_modification_date_column_on_user_row_update();

/*
    Database population
*/
INSERT INTO app_user (username, email) VALUES
    ('userlogin1', 'userlogin1@example.com'),
    ('userlogin2', 'userlogin2@example.com'),
    ('userlogin3', 'userlogin3@example.com');

INSERT INTO link (url) VALUES
    ('google.com'),
    ('linkedin.com'),
    ('yelp.pl'),
    ('tripadvisor.com'),
    ('wikipedia.org');

INSERT INTO user_link (
    name,
    description,
    user_id,
    link_id
) VALUES (
    'user1 link1',
    'user1 link1 description',
    (SELECT id FROM app_user WHERE username = 'userlogin1'),
    (SELECT id FROM link WHERE url = 'linkedin.com')
), (
    'user1 link2',
    'user1 link2 description',
    (SELECT id FROM app_user WHERE username = 'userlogin1'),
    (SELECT id FROM link WHERE url = 'tripadvisor.com')
), (
    'user2 link1',
    'user2 link1 description',
    (SELECT id FROM app_user WHERE username = 'userlogin2'),
    (SELECT id FROM link WHERE url = 'yelp.pl')
), (
    'user2 link2',
    'user2 link2 description',
    (SELECT id FROM app_user WHERE username = 'userlogin2'),
    (SELECT id FROM link WHERE url = 'wikipedia.org')
), (
    'user3 link1',
    'user3 link1 description',
    (SELECT id FROM app_user WHERE username = 'userlogin3'),
    (SELECT id FROM link WHERE url = 'google.com')
);

INSERT INTO shared_link (user_id, target_user_id, link_id) VALUES (
    (SELECT id FROM app_user WHERE username = 'userlogin1'),
    (SELECT id FROM app_user WHERE username = 'userlogin2'),
    (SELECT id FROM link WHERE url = 'tripadvisor.com')
);