--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16 (Debian 16.16-1.pgdg13+1)
-- Dumped by pg_dump version 16.16 (Debian 16.16-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: agent_conversation_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.agent_conversation_messages (
    id character varying(36) NOT NULL,
    conversation_id character varying(36) NOT NULL,
    user_id bigint,
    agent character varying(191) NOT NULL,
    role character varying(25) NOT NULL,
    content text NOT NULL,
    attachments text NOT NULL,
    tool_calls text NOT NULL,
    tool_results text NOT NULL,
    usage text NOT NULL,
    meta text NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: agent_conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.agent_conversations (
    id character varying(36) NOT NULL,
    user_id bigint,
    title character varying(191) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: albums; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.albums (
    name character varying(4064) NOT NULL,
    cover character varying(191) DEFAULT ''::character varying NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    year smallint,
    id character varying(26) NOT NULL,
    user_id integer,
    artist_name character varying(191),
    artist_id character varying(26),
    mbid character varying(36),
    description text,
    small_cover character varying(191)
);


--
-- Name: artists; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.artists (
    name character varying(4064) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    image character varying(191),
    id character varying(26) NOT NULL,
    user_id integer,
    mbid character varying(36),
    description text
);


--
-- Name: audits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audits (
    id bigint NOT NULL,
    user_type character varying(191),
    user_id bigint,
    event character varying(191) NOT NULL,
    auditable_type character varying(191) NOT NULL,
    auditable_id character varying(191) NOT NULL,
    old_values text,
    new_values text,
    url text,
    ip_address inet,
    user_agent character varying(1023),
    tags character varying(191),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: audits_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.audits_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: audits_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.audits_id_seq OWNED BY public.audits.id;


--
-- Name: duplicate_uploads; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.duplicate_uploads (
    id uuid NOT NULL,
    user_id integer NOT NULL,
    existing_song_id character varying(191),
    location character varying(191) NOT NULL,
    storage character varying(191) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    file_name character varying(191)
);


--
-- Name: embeds; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.embeds (
    id character varying(26) NOT NULL,
    user_id integer NOT NULL,
    embeddable_id character varying(36),
    embeddable_type character varying(191) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: encyclopedia_cache; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.encyclopedia_cache (
    key character varying(191) NOT NULL,
    value text NOT NULL,
    expiration integer NOT NULL
);


--
-- Name: failed_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.failed_jobs (
    id bigint NOT NULL,
    uuid character varying(191) NOT NULL,
    connection text NOT NULL,
    queue text NOT NULL,
    payload text NOT NULL,
    exception text NOT NULL,
    failed_at timestamp(0) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.failed_jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.failed_jobs_id_seq OWNED BY public.failed_jobs.id;


--
-- Name: favorites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.favorites (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    favoriteable_id character varying(36) NOT NULL,
    favoriteable_type character varying(191) DEFAULT 'playable'::character varying NOT NULL,
    created_at timestamp(0) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    "position" integer DEFAULT 0 NOT NULL
);


--
-- Name: favorites_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.favorites_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: favorites_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.favorites_id_seq OWNED BY public.favorites.id;


--
-- Name: folders; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.folders (
    id character varying(36) NOT NULL,
    parent_id character varying(36),
    path text NOT NULL,
    hash character varying(32)
);


--
-- Name: genre_song; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.genre_song (
    id bigint NOT NULL,
    song_id character varying(36) NOT NULL,
    genre_id bigint NOT NULL
);


--
-- Name: genre_song_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.genre_song_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: genre_song_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.genre_song_id_seq OWNED BY public.genre_song.id;


--
-- Name: genres; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.genres (
    id bigint NOT NULL,
    public_id character varying(26) NOT NULL,
    name character varying(191) NOT NULL
);


--
-- Name: genres_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.genres_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: genres_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.genres_id_seq OWNED BY public.genres.id;


--
-- Name: hidden_songs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hidden_songs (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    song_id character varying(36) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: hidden_songs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.hidden_songs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: hidden_songs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.hidden_songs_id_seq OWNED BY public.hidden_songs.id;


--
-- Name: interactions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interactions (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    song_id character varying(36) NOT NULL,
    play_count integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    last_played_at timestamp(0) without time zone
);


--
-- Name: interactions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.interactions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: interactions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.interactions_id_seq OWNED BY public.interactions.id;


--
-- Name: jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.jobs (
    id bigint NOT NULL,
    queue character varying(191) NOT NULL,
    payload text NOT NULL,
    attempts smallint NOT NULL,
    reserved_at integer,
    available_at integer NOT NULL,
    created_at integer NOT NULL
);


--
-- Name: jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.jobs_id_seq OWNED BY public.jobs.id;


--
-- Name: licenses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.licenses (
    id bigint NOT NULL,
    key text NOT NULL,
    hash character varying(191),
    instance text,
    meta text,
    expires_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: licenses_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.licenses_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: licenses_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.licenses_id_seq OWNED BY public.licenses.id;


--
-- Name: migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.migrations (
    id integer NOT NULL,
    migration character varying(191) NOT NULL,
    batch integer NOT NULL
);


--
-- Name: migrations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.migrations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: migrations_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.migrations_id_seq OWNED BY public.migrations.id;


--
-- Name: model_has_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.model_has_permissions (
    permission_id bigint NOT NULL,
    model_type character varying(191) NOT NULL,
    model_id bigint NOT NULL
);


--
-- Name: model_has_roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.model_has_roles (
    role_id bigint NOT NULL,
    model_type character varying(191) NOT NULL,
    model_id integer NOT NULL
);


--
-- Name: settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.settings (
    id bigint NOT NULL,
    organization_id character varying(26),
    key character varying(191) NOT NULL,
    value text NOT NULL
);


--
-- Name: organization_scoped_settings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.organization_scoped_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: organization_scoped_settings_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.organization_scoped_settings_id_seq OWNED BY public.settings.id;


--
-- Name: organizations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.organizations (
    id character varying(26) NOT NULL,
    name character varying(191) NOT NULL,
    slug character varying(191),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    owner_id integer
);


--
-- Name: passkeys; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.passkeys (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    name character varying(191) NOT NULL,
    credential_id character varying(191) NOT NULL,
    credential json NOT NULL,
    last_used_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: passkeys_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.passkeys_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: passkeys_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.passkeys_id_seq OWNED BY public.passkeys.id;


--
-- Name: password_resets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.password_resets (
    email character varying(191) NOT NULL,
    token character varying(191) NOT NULL,
    created_at timestamp(0) without time zone NOT NULL
);


--
-- Name: permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.permissions (
    id bigint NOT NULL,
    name character varying(191) NOT NULL,
    guard_name character varying(191) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: permissions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.permissions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: permissions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.permissions_id_seq OWNED BY public.permissions.id;


--
-- Name: personal_access_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.personal_access_tokens (
    id bigint NOT NULL,
    tokenable_type character varying(191) NOT NULL,
    tokenable_id bigint NOT NULL,
    name character varying(191) NOT NULL,
    token character varying(64) NOT NULL,
    abilities text,
    last_used_at timestamp(0) without time zone,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    expires_at timestamp(0) without time zone
);


--
-- Name: personal_access_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.personal_access_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: personal_access_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.personal_access_tokens_id_seq OWNED BY public.personal_access_tokens.id;


--
-- Name: playlist_collaboration_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlist_collaboration_tokens (
    id bigint NOT NULL,
    playlist_id character varying(36) NOT NULL,
    token character varying(36) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: playlist_collaboration_tokens_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.playlist_collaboration_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: playlist_collaboration_tokens_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.playlist_collaboration_tokens_id_seq OWNED BY public.playlist_collaboration_tokens.id;


--
-- Name: playlist_user; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlist_user (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    playlist_id character varying(36) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    role character varying(191) DEFAULT 'collaborator'::character varying NOT NULL,
    "position" integer DEFAULT 0 NOT NULL
);


--
-- Name: playlist_collaborators_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.playlist_collaborators_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: playlist_collaborators_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.playlist_collaborators_id_seq OWNED BY public.playlist_user.id;


--
-- Name: playlist_folders; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlist_folders (
    id character varying(36) NOT NULL,
    name character varying(191) NOT NULL,
    user_id integer NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    parent_id character varying(36)
);


--
-- Name: playlist_playlist_folder; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlist_playlist_folder (
    folder_id character varying(36) NOT NULL,
    playlist_id character varying(36) NOT NULL
);


--
-- Name: playlist_song; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlist_song (
    id integer NOT NULL,
    playlist_id character varying(36) NOT NULL,
    song_id character varying(36) NOT NULL,
    user_id integer NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    "position" integer DEFAULT 0 NOT NULL
);


--
-- Name: playlist_song_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.playlist_song_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: playlist_song_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.playlist_song_id_seq OWNED BY public.playlist_song.id;


--
-- Name: playlists; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.playlists (
    id character varying(36) NOT NULL,
    name character varying(4064) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    rules text,
    cover character varying(191),
    description text DEFAULT ''::text NOT NULL
);


--
-- Name: playlists_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.playlists_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: playlists_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.playlists_id_seq OWNED BY public.playlists.id;


--
-- Name: plays; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.plays (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    song_id character varying(36) NOT NULL,
    played_at timestamp(0) without time zone NOT NULL
);


--
-- Name: plays_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.plays_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: plays_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.plays_id_seq OWNED BY public.plays.id;


--
-- Name: podcast_user; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.podcast_user (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    podcast_id character varying(36) NOT NULL,
    state text,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: podcast_user_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.podcast_user_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: podcast_user_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.podcast_user_id_seq OWNED BY public.podcast_user.id;


--
-- Name: podcasts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.podcasts (
    id character varying(36) NOT NULL,
    url character varying(191) NOT NULL,
    link character varying(191) NOT NULL,
    title text NOT NULL,
    image text NOT NULL,
    author character varying(191),
    description text NOT NULL,
    categories text NOT NULL,
    explicit boolean NOT NULL,
    language character varying(191) NOT NULL,
    metadata text NOT NULL,
    added_by integer,
    last_synced_at timestamp(0) without time zone NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: COLUMN podcasts.url; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.podcasts.url IS 'The URL to the podcast feed';


--
-- Name: COLUMN podcasts.link; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.podcasts.link IS 'The link to the podcast website';


--
-- Name: queue_states; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.queue_states (
    id integer NOT NULL,
    user_id integer NOT NULL,
    song_ids text NOT NULL,
    current_song_id character varying(36),
    playback_position integer DEFAULT 0 NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    changed_by character varying(191)
);


--
-- Name: queue_states_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.queue_states_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: queue_states_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.queue_states_id_seq OWNED BY public.queue_states.id;


--
-- Name: radio_stations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.radio_stations (
    id character varying(26) NOT NULL,
    user_id integer NOT NULL,
    name character varying(191) NOT NULL,
    url character varying(191) NOT NULL,
    logo character varying(191),
    description text,
    is_public boolean DEFAULT false NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    homepage_url character varying(191)
);


--
-- Name: ratings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ratings (
    id bigint NOT NULL,
    user_id integer NOT NULL,
    rateable_id character varying(36) NOT NULL,
    rateable_type character varying(191) NOT NULL,
    rating smallint NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: ratings_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.ratings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: ratings_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.ratings_id_seq OWNED BY public.ratings.id;


--
-- Name: role_has_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.role_has_permissions (
    permission_id bigint NOT NULL,
    role_id bigint NOT NULL
);


--
-- Name: roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.roles (
    id bigint NOT NULL,
    name character varying(191) NOT NULL,
    guard_name character varying(191) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: roles_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.roles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: roles_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.roles_id_seq OWNED BY public.roles.id;


--
-- Name: scanned_files; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scanned_files (
    id bigint NOT NULL,
    scan_id character varying(36) NOT NULL,
    path text NOT NULL,
    path_hash character varying(32) NOT NULL,
    type character varying(16) NOT NULL,
    error text,
    created_at timestamp(0) without time zone
);


--
-- Name: scanned_files_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.scanned_files_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: scanned_files_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.scanned_files_id_seq OWNED BY public.scanned_files.id;


--
-- Name: song_analyses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.song_analyses (
    song_id character varying(191) NOT NULL,
    loudness double precision NOT NULL,
    true_peak double precision NOT NULL,
    waveform json NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: songs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.songs (
    id character varying(36) NOT NULL,
    title character varying(4064) NOT NULL,
    length double precision NOT NULL,
    lyrics text NOT NULL,
    path text NOT NULL,
    mtime integer NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    track integer,
    disc integer DEFAULT 1 NOT NULL,
    year integer,
    owner_id integer,
    is_public boolean DEFAULT false NOT NULL,
    storage character varying(191),
    podcast_id character varying(36),
    episode_guid character varying(191),
    episode_metadata text,
    folder_id character varying(36),
    mime_type character varying(191),
    artist_name character varying(191),
    album_name character varying(191),
    artist_id character varying(26),
    album_id character varying(26),
    hash character varying(191),
    file_size bigint,
    mbid character varying(36),
    path_hash character varying(32),
    track_label character varying(8),
    title_sort character varying(191) DEFAULT ''::character varying NOT NULL
);


--
-- Name: themes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.themes (
    id character varying(26) NOT NULL,
    user_id integer NOT NULL,
    name character varying(191) NOT NULL,
    thumbnail character varying(191),
    properties text NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone
);


--
-- Name: transcodes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.transcodes (
    id character varying(36) NOT NULL,
    song_id character varying(191) NOT NULL,
    bit_rate integer NOT NULL,
    location text NOT NULL,
    hash character varying(32) NOT NULL,
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    file_size bigint,
    is_preview boolean DEFAULT false NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id integer NOT NULL,
    name character varying(191) NOT NULL,
    email character varying(191) NOT NULL,
    password character varying(60),
    remember_token character varying(100),
    created_at timestamp(0) without time zone,
    updated_at timestamp(0) without time zone,
    preferences text,
    invitation_token character varying(36),
    invited_at timestamp(0) without time zone,
    invitation_accepted_at timestamp(0) without time zone,
    invited_by_id integer,
    avatar character varying(191),
    sso_provider character varying(191),
    sso_id character varying(191),
    public_id character varying(36),
    organization_id character varying(26) NOT NULL,
    subsonic_api_key text,
    subsonic_api_key_hash character varying(64),
    two_factor_secret text,
    two_factor_recovery_codes text,
    two_factor_confirmed_at timestamp(0) without time zone,
    deletion_requested_at timestamp(0) without time zone
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.users_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: audits id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audits ALTER COLUMN id SET DEFAULT nextval('public.audits_id_seq'::regclass);


--
-- Name: failed_jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs ALTER COLUMN id SET DEFAULT nextval('public.failed_jobs_id_seq'::regclass);


--
-- Name: favorites id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorites ALTER COLUMN id SET DEFAULT nextval('public.favorites_id_seq'::regclass);


--
-- Name: genre_song id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genre_song ALTER COLUMN id SET DEFAULT nextval('public.genre_song_id_seq'::regclass);


--
-- Name: genres id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genres ALTER COLUMN id SET DEFAULT nextval('public.genres_id_seq'::regclass);


--
-- Name: hidden_songs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hidden_songs ALTER COLUMN id SET DEFAULT nextval('public.hidden_songs_id_seq'::regclass);


--
-- Name: interactions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interactions ALTER COLUMN id SET DEFAULT nextval('public.interactions_id_seq'::regclass);


--
-- Name: jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs ALTER COLUMN id SET DEFAULT nextval('public.jobs_id_seq'::regclass);


--
-- Name: licenses id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licenses ALTER COLUMN id SET DEFAULT nextval('public.licenses_id_seq'::regclass);


--
-- Name: migrations id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.migrations ALTER COLUMN id SET DEFAULT nextval('public.migrations_id_seq'::regclass);


--
-- Name: passkeys id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.passkeys ALTER COLUMN id SET DEFAULT nextval('public.passkeys_id_seq'::regclass);


--
-- Name: permissions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions ALTER COLUMN id SET DEFAULT nextval('public.permissions_id_seq'::regclass);


--
-- Name: personal_access_tokens id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens ALTER COLUMN id SET DEFAULT nextval('public.personal_access_tokens_id_seq'::regclass);


--
-- Name: playlist_collaboration_tokens id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_collaboration_tokens ALTER COLUMN id SET DEFAULT nextval('public.playlist_collaboration_tokens_id_seq'::regclass);


--
-- Name: playlist_song id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_song ALTER COLUMN id SET DEFAULT nextval('public.playlist_song_id_seq'::regclass);


--
-- Name: playlist_user id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_user ALTER COLUMN id SET DEFAULT nextval('public.playlist_collaborators_id_seq'::regclass);


--
-- Name: plays id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plays ALTER COLUMN id SET DEFAULT nextval('public.plays_id_seq'::regclass);


--
-- Name: podcast_user id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcast_user ALTER COLUMN id SET DEFAULT nextval('public.podcast_user_id_seq'::regclass);


--
-- Name: queue_states id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queue_states ALTER COLUMN id SET DEFAULT nextval('public.queue_states_id_seq'::regclass);


--
-- Name: ratings id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ratings ALTER COLUMN id SET DEFAULT nextval('public.ratings_id_seq'::regclass);


--
-- Name: roles id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles ALTER COLUMN id SET DEFAULT nextval('public.roles_id_seq'::regclass);


--
-- Name: scanned_files id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scanned_files ALTER COLUMN id SET DEFAULT nextval('public.scanned_files_id_seq'::regclass);


--
-- Name: settings id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.settings ALTER COLUMN id SET DEFAULT nextval('public.organization_scoped_settings_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Data for Name: agent_conversation_messages; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.agent_conversation_messages (id, conversation_id, user_id, agent, role, content, attachments, tool_calls, tool_results, usage, meta, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: agent_conversations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.agent_conversations (id, user_id, title, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: albums; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.albums (name, cover, created_at, updated_at, year, id, user_id, artist_name, artist_id, mbid, description, small_cover) FROM stdin;
\.


--
-- Data for Name: artists; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.artists (name, created_at, updated_at, image, id, user_id, mbid, description) FROM stdin;
\.


--
-- Data for Name: audits; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.audits (id, user_type, user_id, event, auditable_type, auditable_id, old_values, new_values, url, ip_address, user_agent, tags, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: duplicate_uploads; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.duplicate_uploads (id, user_id, existing_song_id, location, storage, created_at, updated_at, file_name) FROM stdin;
\.


--
-- Data for Name: embeds; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.embeds (id, user_id, embeddable_id, embeddable_type, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: encyclopedia_cache; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.encyclopedia_cache (key, value, expiration) FROM stdin;
\.


--
-- Data for Name: failed_jobs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.failed_jobs (id, uuid, connection, queue, payload, exception, failed_at) FROM stdin;
\.


--
-- Data for Name: favorites; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.favorites (id, user_id, favoriteable_id, favoriteable_type, created_at, "position") FROM stdin;
\.


--
-- Data for Name: folders; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.folders (id, parent_id, path, hash) FROM stdin;
\.


--
-- Data for Name: genre_song; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.genre_song (id, song_id, genre_id) FROM stdin;
\.


--
-- Data for Name: genres; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.genres (id, public_id, name) FROM stdin;
\.


--
-- Data for Name: hidden_songs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.hidden_songs (id, user_id, song_id, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: interactions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.interactions (id, user_id, song_id, play_count, created_at, updated_at, last_played_at) FROM stdin;
\.


--
-- Data for Name: jobs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.jobs (id, queue, payload, attempts, reserved_at, available_at, created_at) FROM stdin;
\.


--
-- Data for Name: licenses; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.licenses (id, key, hash, instance, meta, expires_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: migrations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.migrations (id, migration, batch) FROM stdin;
1	2014_10_12_000000_create_users_table	1
2	2014_10_12_100000_create_password_resets_table	1
3	2015_11_23_074600_create_artists_table	1
4	2015_11_23_074709_create_albums_table	1
5	2015_11_23_074713_create_songs_table	1
6	2015_11_23_074723_create_playlists_table	1
7	2015_11_23_074733_create_interactions_table	1
8	2015_11_23_082854_create_playlist_song_table	1
9	2015_11_25_033351_create_settings_table	1
10	2015_12_18_072523_add_preferences_to_users_table	1
11	2015_12_22_092542_add_image_to_artists_table	1
12	2016_03_20_134512_add_track_into_songs	1
13	2016_04_15_121215_add_is_complilation_into_albums	1
14	2016_04_15_125237_add_contributing_artist_id_into_songs	1
15	2016_04_16_082627_create_various_artists	1
16	2016_06_16_134516_cascade_delete_user	1
17	2016_07_09_054503_fix_artist_autoindex_value	1
18	2017_04_21_092159_copy_artist_to_contributing_artist	1
19	2017_04_22_161504_drop_is_complication_from_albums	1
20	2017_04_29_025836_rename_contributing_artist_id	1
21	2017_11_27_184010_add_disc_into_songs	1
22	2018_11_03_182520_add_rules_into_playlists	1
23	2019_12_14_000001_create_personal_access_tokens_table	1
24	2021_06_04_153259_convert_user_preferences_from_array_to_json	1
25	2021_12_06_164648_increase_string_columns_length	1
26	2022_06_11_091750_add_indexes	1
27	2022_07_05_085742_remove_default_album_covers	1
28	2022_07_07_203511_convert_settings_to_json	1
29	2022_08_01_093952_use_uuids_for_song_ids	1
30	2022_08_04_092531_drop_contributing_artist_id	1
31	2022_08_10_075423_support_playlist_folders	1
32	2022_09_21_084050_more_tags	1
33	2022_10_18_064917_add_index_to_postgresql	1
34	2022_11_08_144634_add_last_played_at_into_interactions_table	1
35	2023_04_17_114909_convert_playlist_rule_ids_to_uuid	1
36	2023_08_20_122210_support_user_invitation	1
37	2023_12_28_223335_create_queue_states_table	1
38	2024_01_03_104241_support_multi_tenant	1
39	2024_01_05_102651_add_license_support	1
40	2024_01_12_101606_add_own_songs_only_into_playlists_table	1
41	2024_01_16_215642_use_uuids_for_playlists	1
42	2024_01_16_223123_add_playlist_collaborations_table	1
43	2024_01_16_223632_add_timestamps_and_user_id_into_playlist_song_table	1
44	2024_01_17_104332_create_playlist_collaboration_tokens_table	1
45	2024_01_27_171649_add_position_into_playlists_table	1
46	2024_02_05_171703_add_storage_into_songs_table	1
47	2024_02_24_085736_add_playlist_cover	1
48	2024_03_19_204549_add_user_avatar	1
49	2024_03_26_094029_add_playlist_folder_playlist_table	1
50	2024_03_28_132619_add_user_sso_provider	1
51	2024_03_31_094353_add_sso_id_into_users_table	1
52	2024_04_18_093120_upgrade_sanctum_from2_to3	1
53	2024_05_08_094243_create_podcast_related_tables	1
54	2024_07_14_180751_convert_json_columns_to_text	1
55	2025_05_13_114436_add_release_year_to_albums	1
56	2025_05_15_172148_create_audits_table	1
57	2025_05_17_131024_add_folders_table	1
58	2025_05_18_181238_change_auditable_id_type	1
59	2025_05_28_125915_add_hash_to_folders_table	1
60	2025_06_03_121538_modify_playlist-user_relationship	1
61	2025_06_04_180008_add_public_id_column_into_users_table	1
62	2025_06_07_160704_add_transcodes_table	1
63	2025_06_12_150202_user-scope_artists_and_albums	1
64	2025_06_16_141017_create_organizations_table	1
65	2025_06_17_125054_add_mime_type_to_songs_table	1
66	2025_06_25_103531_add_genres_table	1
67	2025_07_02_085134_create_jobs_table	1
68	2025_07_02_092423_create_failed_jobs_table	1
69	2025_07_04_090408_denormalize_artist_albums	1
70	2025_07_11_100738_remove_own_songs_only_setting	1
71	2025_07_18_105237_favorites	1
72	2025_07_20_165224_migrate_foreign_keys_to_ulid	1
73	2025_07_20_165324_backfill_ulid_foreign_keys	1
74	2025_07_20_165510_promote_public_ids	1
75	2025_08_08_085019_support_radio_stations	1
76	2025_08_27_144419_add_hash_to_songs_table	1
77	2025_09_04_055648_add_description_to_playlists_table	1
78	2025_09_12_133454_add_embeds_table	1
79	2025_09_21_062502_create_permission_tables	1
80	2025_09_21_063859_create_default_roles_and_permissions	1
81	2025_09_23_025435_migrate_admins	1
82	2025_10_06_195925_add_file_size_to_songs_and_transcodes	1
83	2025_10_17_125814_add_themes_table	1
84	2026_01_11_000001_create_agent_conversations_table	1
85	2026_03_09_061438_add_fulltext_index_to_songs_lyrics	1
86	2026_03_18_171005_create_duplicate_uploads_table	1
87	2026_03_18_213444_add_position_to_favorites_table	1
88	2026_04_02_132251_add_missing_indexes_for_query_performance	1
89	2026_05_08_212314_add_guest_role	1
90	2026_05_26_213550_tune_fulltext_search_indexes	1
91	2026_05_27_200733_revert_fulltext_search_indexes	1
92	2026_05_27_202352_add_subsonic_api_key_to_users	1
93	2026_05_28_164312_create_ratings_table	1
94	2026_05_29_165950_add_homepage_url_to_radio_stations	1
95	2026_05_30_173004_encrypt_subsonic_api_key	1
96	2026_05_31_152658_add_changed_by_to_queue_states	1
97	2026_06_07_184743_add_two_factor_columns_to_users_table	1
98	2026_06_11_171617_make_users_password_nullable	1
99	2026_07_01_192707_add_composite_index_to_interactions_table	1
100	2026_07_11_114156_add_parent_id_to_playlist_folders_table	1
101	2026_09_11_170000_add_mbid_to_songs_albums_and_artists_tables	1
102	2026_09_15_090000_encrypt_integration_tokens_in_user_preferences	1
103	2026_09_19_120000_give_organizations_an_owner	1
104	2026_09_24_171015_make_organization_slug_optional	1
105	2026_09_27_100000_scope_settings_to_organizations	1
106	2026_09_27_100100_move_ai_settings_into_the_default_organization	1
107	2026_09_27_120000_move_branding_into_the_default_organization	1
108	2026_09_30_100000_create_encyclopedia_cache_table	1
109	2026_10_02_065658_create_song_analyses_table	1
110	2026_10_08_203918_create_passkeys_table	1
111	2026_10_09_152143_create_plays_table	1
112	2026_10_10_093327_add_album_and_artist_indexes_to_postgresql	1
113	2026_10_10_142907_add_description_to_artists_and_albums	1
114	2026_10_11_141829_index_foreign_keys_on_postgresql	1
115	2026_10_12_174025_add_created_at_index_to_songs_table	1
116	2026_10_12_174834_index_foreign_keys_missing_an_index	1
117	2026_10_13_000000_add_path_hash_to_songs_table	1
118	2026_10_14_185744_add_sort_and_duplicate_check_indexes	1
119	2026_10_14_193128_add_public_owner_index_to_songs_table	1
120	2026_10_14_214416_add_artist_album_index_to_songs_table	1
121	2026_10_14_220907_add_small_cover_to_albums_table	1
122	2026_10_14_221210_add_case_insensitive_text_indexes_to_songs_table	1
123	2026_10_14_223913_add_playlist_position_index_to_playlist_song_table	1
124	2026_10_14_225323_add_sort_and_id_indexes_to_songs_table	1
125	2026_10_14_225757_add_deletion_requested_at_to_users_table	1
126	2026_10_14_231331_create_scanned_files_table	1
127	2026_10_19_184949_scope_episode_guids_to_their_podcast	1
128	2026_10_20_162958_add_file_name_to_duplicate_uploads_table	1
129	2026_10_25_120000_align_scanned_files_path_hash_charset_with_songs	1
130	2026_10_27_131333_add_is_preview_to_transcodes_table	1
131	2026_10_29_232429_make_embeddable_id_nullable_on_embeds_table	1
132	2026_11_01_134750_add_track_label_to_songs_table	1
133	2026_11_22_170000_create_hidden_songs_table	1
134	2026_11_26_200441_add_title_sort_to_songs_table	1
\.


--
-- Data for Name: model_has_permissions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.model_has_permissions (permission_id, model_type, model_id) FROM stdin;
\.


--
-- Data for Name: model_has_roles; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.model_has_roles (role_id, model_type, model_id) FROM stdin;
\.


--
-- Data for Name: organizations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.organizations (id, name, slug, created_at, updated_at, owner_id) FROM stdin;
01m9bp3p9mgqmgnsdgt4hwwzy6	Koel	koel	2026-12-08 20:39:20	2026-12-08 20:39:20	\N
\.


--
-- Data for Name: passkeys; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.passkeys (id, user_id, name, credential_id, credential, last_used_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: password_resets; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.password_resets (email, token, created_at) FROM stdin;
\.


--
-- Data for Name: permissions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.permissions (id, name, guard_name, created_at, updated_at) FROM stdin;
1	manage settings	api	2026-12-08 20:39:20	2026-12-08 20:39:20
2	manage users	api	2026-12-08 20:39:20	2026-12-08 20:39:20
3	manage songs	api	2026-12-08 20:39:20	2026-12-08 20:39:20
4	manage radio stations	api	2026-12-08 20:39:20	2026-12-08 20:39:20
5	manage podcasts	api	2026-12-08 20:39:20	2026-12-08 20:39:20
\.


--
-- Data for Name: personal_access_tokens; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.personal_access_tokens (id, tokenable_type, tokenable_id, name, token, abilities, last_used_at, created_at, updated_at, expires_at) FROM stdin;
\.


--
-- Data for Name: playlist_collaboration_tokens; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlist_collaboration_tokens (id, playlist_id, token, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: playlist_folders; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlist_folders (id, name, user_id, created_at, updated_at, parent_id) FROM stdin;
\.


--
-- Data for Name: playlist_playlist_folder; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlist_playlist_folder (folder_id, playlist_id) FROM stdin;
\.


--
-- Data for Name: playlist_song; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlist_song (id, playlist_id, song_id, user_id, created_at, updated_at, "position") FROM stdin;
\.


--
-- Data for Name: playlist_user; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlist_user (id, user_id, playlist_id, created_at, updated_at, role, "position") FROM stdin;
\.


--
-- Data for Name: playlists; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.playlists (id, name, created_at, updated_at, rules, cover, description) FROM stdin;
\.


--
-- Data for Name: plays; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.plays (id, user_id, song_id, played_at) FROM stdin;
\.


--
-- Data for Name: podcast_user; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.podcast_user (id, user_id, podcast_id, state, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: podcasts; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.podcasts (id, url, link, title, image, author, description, categories, explicit, language, metadata, added_by, last_synced_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: queue_states; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.queue_states (id, user_id, song_ids, current_song_id, playback_position, created_at, updated_at, changed_by) FROM stdin;
\.


--
-- Data for Name: radio_stations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.radio_stations (id, user_id, name, url, logo, description, is_public, created_at, updated_at, homepage_url) FROM stdin;
\.


--
-- Data for Name: ratings; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.ratings (id, user_id, rateable_id, rateable_type, rating, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: role_has_permissions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.role_has_permissions (permission_id, role_id) FROM stdin;
1	1
2	1
3	1
4	1
5	1
2	2
5	2
3	2
4	2
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.roles (id, name, guard_name, created_at, updated_at) FROM stdin;
1	admin	api	2026-12-08 20:39:20	2026-12-08 20:39:20
2	manager	api	2026-12-08 20:39:20	2026-12-08 20:39:20
3	user	api	2026-12-08 20:39:20	2026-12-08 20:39:20
4	guest	api	2026-12-08 20:39:20	2026-12-08 20:39:20
\.


--
-- Data for Name: scanned_files; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.scanned_files (id, scan_id, path, path_hash, type, error, created_at) FROM stdin;
\.


--
-- Data for Name: settings; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.settings (id, organization_id, key, value) FROM stdin;
\.


--
-- Data for Name: song_analyses; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.song_analyses (song_id, loudness, true_peak, waveform, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: songs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.songs (id, title, length, lyrics, path, mtime, created_at, updated_at, track, disc, year, owner_id, is_public, storage, podcast_id, episode_guid, episode_metadata, folder_id, mime_type, artist_name, album_name, artist_id, album_id, hash, file_size, mbid, path_hash, track_label, title_sort) FROM stdin;
\.


--
-- Data for Name: themes; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.themes (id, user_id, name, thumbnail, properties, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: transcodes; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.transcodes (id, song_id, bit_rate, location, hash, created_at, updated_at, file_size, is_preview) FROM stdin;
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.users (id, name, email, password, remember_token, created_at, updated_at, preferences, invitation_token, invited_at, invitation_accepted_at, invited_by_id, avatar, sso_provider, sso_id, public_id, organization_id, subsonic_api_key, subsonic_api_key_hash, two_factor_secret, two_factor_recovery_codes, two_factor_confirmed_at, deletion_requested_at) FROM stdin;
\.


--
-- Name: audits_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.audits_id_seq', 1, false);


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.failed_jobs_id_seq', 1, false);


--
-- Name: favorites_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.favorites_id_seq', 1, false);


--
-- Name: genre_song_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.genre_song_id_seq', 1, false);


--
-- Name: genres_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.genres_id_seq', 1, false);


--
-- Name: hidden_songs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.hidden_songs_id_seq', 1, false);


--
-- Name: interactions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.interactions_id_seq', 1, false);


--
-- Name: jobs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.jobs_id_seq', 1, false);


--
-- Name: licenses_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.licenses_id_seq', 1, false);


--
-- Name: migrations_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.migrations_id_seq', 134, true);


--
-- Name: organization_scoped_settings_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.organization_scoped_settings_id_seq', 1, false);


--
-- Name: passkeys_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.passkeys_id_seq', 1, false);


--
-- Name: permissions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.permissions_id_seq', 5, true);


--
-- Name: personal_access_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.personal_access_tokens_id_seq', 1, false);


--
-- Name: playlist_collaboration_tokens_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.playlist_collaboration_tokens_id_seq', 1, false);


--
-- Name: playlist_collaborators_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.playlist_collaborators_id_seq', 1, false);


--
-- Name: playlist_song_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.playlist_song_id_seq', 1, false);


--
-- Name: playlists_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.playlists_id_seq', 1, false);


--
-- Name: plays_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.plays_id_seq', 1, false);


--
-- Name: podcast_user_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.podcast_user_id_seq', 1, false);


--
-- Name: queue_states_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.queue_states_id_seq', 1, false);


--
-- Name: ratings_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.ratings_id_seq', 1, false);


--
-- Name: roles_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.roles_id_seq', 4, true);


--
-- Name: scanned_files_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.scanned_files_id_seq', 1, false);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.users_id_seq', 1, false);


--
-- Name: agent_conversation_messages agent_conversation_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.agent_conversation_messages
    ADD CONSTRAINT agent_conversation_messages_pkey PRIMARY KEY (id);


--
-- Name: agent_conversations agent_conversations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.agent_conversations
    ADD CONSTRAINT agent_conversations_pkey PRIMARY KEY (id);


--
-- Name: albums albums_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.albums
    ADD CONSTRAINT albums_pkey PRIMARY KEY (id);


--
-- Name: albums albums_public_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.albums
    ADD CONSTRAINT albums_public_id_unique UNIQUE (id);


--
-- Name: artists artists_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.artists
    ADD CONSTRAINT artists_pkey PRIMARY KEY (id);


--
-- Name: artists artists_public_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.artists
    ADD CONSTRAINT artists_public_id_unique UNIQUE (id);


--
-- Name: audits audits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audits
    ADD CONSTRAINT audits_pkey PRIMARY KEY (id);


--
-- Name: duplicate_uploads duplicate_uploads_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.duplicate_uploads
    ADD CONSTRAINT duplicate_uploads_pkey PRIMARY KEY (id);


--
-- Name: embeds embeds_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.embeds
    ADD CONSTRAINT embeds_pkey PRIMARY KEY (id);


--
-- Name: encyclopedia_cache encyclopedia_cache_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.encyclopedia_cache
    ADD CONSTRAINT encyclopedia_cache_pkey PRIMARY KEY (key);


--
-- Name: failed_jobs failed_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_pkey PRIMARY KEY (id);


--
-- Name: failed_jobs failed_jobs_uuid_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_uuid_unique UNIQUE (uuid);


--
-- Name: favorites favorites_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorites
    ADD CONSTRAINT favorites_pkey PRIMARY KEY (id);


--
-- Name: favorites favorites_user_id_favoriteable_id_favoriteable_type_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorites
    ADD CONSTRAINT favorites_user_id_favoriteable_id_favoriteable_type_unique UNIQUE (user_id, favoriteable_id, favoriteable_type);


--
-- Name: folders folders_hash_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.folders
    ADD CONSTRAINT folders_hash_unique UNIQUE (hash);


--
-- Name: folders folders_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.folders
    ADD CONSTRAINT folders_pkey PRIMARY KEY (id);


--
-- Name: genre_song genre_song_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genre_song
    ADD CONSTRAINT genre_song_pkey PRIMARY KEY (id);


--
-- Name: genres genres_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genres
    ADD CONSTRAINT genres_pkey PRIMARY KEY (id);


--
-- Name: genres genres_public_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genres
    ADD CONSTRAINT genres_public_id_unique UNIQUE (public_id);


--
-- Name: hidden_songs hidden_songs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hidden_songs
    ADD CONSTRAINT hidden_songs_pkey PRIMARY KEY (id);


--
-- Name: hidden_songs hidden_songs_user_id_song_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hidden_songs
    ADD CONSTRAINT hidden_songs_user_id_song_id_unique UNIQUE (user_id, song_id);


--
-- Name: interactions interactions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interactions
    ADD CONSTRAINT interactions_pkey PRIMARY KEY (id);


--
-- Name: jobs jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_pkey PRIMARY KEY (id);


--
-- Name: licenses licenses_hash_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licenses
    ADD CONSTRAINT licenses_hash_unique UNIQUE (hash);


--
-- Name: licenses licenses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.licenses
    ADD CONSTRAINT licenses_pkey PRIMARY KEY (id);


--
-- Name: migrations migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.migrations
    ADD CONSTRAINT migrations_pkey PRIMARY KEY (id);


--
-- Name: model_has_permissions model_has_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_permissions
    ADD CONSTRAINT model_has_permissions_pkey PRIMARY KEY (permission_id, model_id, model_type);


--
-- Name: model_has_roles model_has_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_roles
    ADD CONSTRAINT model_has_roles_pkey PRIMARY KEY (role_id, model_id, model_type);


--
-- Name: settings organization_scoped_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.settings
    ADD CONSTRAINT organization_scoped_settings_pkey PRIMARY KEY (id);


--
-- Name: organizations organizations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_pkey PRIMARY KEY (id);


--
-- Name: organizations organizations_slug_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_slug_unique UNIQUE (slug);


--
-- Name: passkeys passkeys_credential_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_credential_id_unique UNIQUE (credential_id);


--
-- Name: passkeys passkeys_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_pkey PRIMARY KEY (id);


--
-- Name: permissions permissions_name_guard_name_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_name_guard_name_unique UNIQUE (name, guard_name);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);


--
-- Name: personal_access_tokens personal_access_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens
    ADD CONSTRAINT personal_access_tokens_pkey PRIMARY KEY (id);


--
-- Name: personal_access_tokens personal_access_tokens_token_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.personal_access_tokens
    ADD CONSTRAINT personal_access_tokens_token_unique UNIQUE (token);


--
-- Name: playlist_collaboration_tokens playlist_collaboration_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_collaboration_tokens
    ADD CONSTRAINT playlist_collaboration_tokens_pkey PRIMARY KEY (id);


--
-- Name: playlist_collaboration_tokens playlist_collaboration_tokens_token_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_collaboration_tokens
    ADD CONSTRAINT playlist_collaboration_tokens_token_unique UNIQUE (token);


--
-- Name: playlist_user playlist_collaborators_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_user
    ADD CONSTRAINT playlist_collaborators_pkey PRIMARY KEY (id);


--
-- Name: playlist_folders playlist_folders_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_folders
    ADD CONSTRAINT playlist_folders_pkey PRIMARY KEY (id);


--
-- Name: playlist_playlist_folder playlist_playlist_folder_folder_id_playlist_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_playlist_folder
    ADD CONSTRAINT playlist_playlist_folder_folder_id_playlist_id_unique UNIQUE (folder_id, playlist_id);


--
-- Name: playlist_song playlist_song_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_song
    ADD CONSTRAINT playlist_song_pkey PRIMARY KEY (id);


--
-- Name: playlists playlists_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlists
    ADD CONSTRAINT playlists_pkey PRIMARY KEY (id);


--
-- Name: plays plays_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plays
    ADD CONSTRAINT plays_pkey PRIMARY KEY (id);


--
-- Name: podcast_user podcast_user_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcast_user
    ADD CONSTRAINT podcast_user_pkey PRIMARY KEY (id);


--
-- Name: podcasts podcasts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcasts
    ADD CONSTRAINT podcasts_pkey PRIMARY KEY (id);


--
-- Name: podcasts podcasts_url_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcasts
    ADD CONSTRAINT podcasts_url_unique UNIQUE (url);


--
-- Name: queue_states queue_states_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queue_states
    ADD CONSTRAINT queue_states_pkey PRIMARY KEY (id);


--
-- Name: radio_stations radio_stations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.radio_stations
    ADD CONSTRAINT radio_stations_pkey PRIMARY KEY (id);


--
-- Name: ratings ratings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT ratings_pkey PRIMARY KEY (id);


--
-- Name: ratings ratings_user_id_rateable_id_rateable_type_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT ratings_user_id_rateable_id_rateable_type_unique UNIQUE (user_id, rateable_id, rateable_type);


--
-- Name: role_has_permissions role_has_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_pkey PRIMARY KEY (permission_id, role_id);


--
-- Name: roles roles_name_guard_name_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_name_guard_name_unique UNIQUE (name, guard_name);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: scanned_files scanned_files_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scanned_files
    ADD CONSTRAINT scanned_files_pkey PRIMARY KEY (id);


--
-- Name: settings settings_organization_id_key_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.settings
    ADD CONSTRAINT settings_organization_id_key_unique UNIQUE (organization_id, key);


--
-- Name: song_analyses song_analyses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.song_analyses
    ADD CONSTRAINT song_analyses_pkey PRIMARY KEY (song_id);


--
-- Name: songs songs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_pkey PRIMARY KEY (id);


--
-- Name: songs songs_podcast_id_episode_guid_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_podcast_id_episode_guid_unique UNIQUE (podcast_id, episode_guid);


--
-- Name: themes themes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.themes
    ADD CONSTRAINT themes_pkey PRIMARY KEY (id);


--
-- Name: transcodes transcodes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transcodes
    ADD CONSTRAINT transcodes_pkey PRIMARY KEY (id);


--
-- Name: transcodes transcodes_song_id_bit_rate_is_preview_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transcodes
    ADD CONSTRAINT transcodes_song_id_bit_rate_is_preview_unique UNIQUE (song_id, bit_rate, is_preview);


--
-- Name: users users_email_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_unique UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: users users_public_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_public_id_unique UNIQUE (public_id);


--
-- Name: users users_sso_provider_sso_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_sso_provider_sso_id_unique UNIQUE (sso_provider, sso_id);


--
-- Name: users users_subsonic_api_key_hash_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_subsonic_api_key_hash_unique UNIQUE (subsonic_api_key_hash);


--
-- Name: agent_conversation_messages_conversation_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX agent_conversation_messages_conversation_id_index ON public.agent_conversation_messages USING btree (conversation_id);


--
-- Name: agent_conversation_messages_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX agent_conversation_messages_user_id_index ON public.agent_conversation_messages USING btree (user_id);


--
-- Name: agent_conversations_user_id_updated_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX agent_conversations_user_id_updated_at_index ON public.agent_conversations USING btree (user_id, updated_at);


--
-- Name: albums_artist_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX albums_artist_id_index ON public.albums USING btree (artist_id);


--
-- Name: albums_artist_name_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX albums_artist_name_index ON public.albums USING btree (artist_name);


--
-- Name: albums_mbid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX albums_mbid_index ON public.albums USING btree (mbid);


--
-- Name: albums_name_fulltext; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX albums_name_fulltext ON public.albums USING gin (to_tsvector('english'::regconfig, (name)::text));


--
-- Name: albums_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX albums_user_id_index ON public.albums USING btree (user_id);


--
-- Name: artists_mbid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX artists_mbid_index ON public.artists USING btree (mbid);


--
-- Name: artists_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX artists_user_id_index ON public.artists USING btree (user_id);


--
-- Name: audits_auditable_type_auditable_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX audits_auditable_type_auditable_id_index ON public.audits USING btree (auditable_type, auditable_id);


--
-- Name: audits_user_id_user_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX audits_user_id_user_type_index ON public.audits USING btree (user_id, user_type);


--
-- Name: conversation_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX conversation_index ON public.agent_conversation_messages USING btree (conversation_id, user_id, updated_at);


--
-- Name: duplicate_uploads_existing_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX duplicate_uploads_existing_song_id_index ON public.duplicate_uploads USING btree (existing_song_id);


--
-- Name: duplicate_uploads_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX duplicate_uploads_user_id_index ON public.duplicate_uploads USING btree (user_id);


--
-- Name: embeds_embeddable_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX embeds_embeddable_id_index ON public.embeds USING btree (embeddable_id);


--
-- Name: embeds_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX embeds_user_id_index ON public.embeds USING btree (user_id);


--
-- Name: encyclopedia_cache_expiration_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX encyclopedia_cache_expiration_index ON public.encyclopedia_cache USING btree (expiration);


--
-- Name: favorites_position_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX favorites_position_index ON public.favorites USING btree ("position");


--
-- Name: favorites_user_id_favoriteable_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX favorites_user_id_favoriteable_type_index ON public.favorites USING btree (user_id, favoriteable_type);


--
-- Name: folders_parent_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX folders_parent_id_index ON public.folders USING btree (parent_id);


--
-- Name: genre_song_genre_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX genre_song_genre_id_index ON public.genre_song USING btree (genre_id);


--
-- Name: genre_song_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX genre_song_song_id_index ON public.genre_song USING btree (song_id);


--
-- Name: interactions_song_id_user_id_last_played_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX interactions_song_id_user_id_last_played_at_index ON public.interactions USING btree (song_id, user_id, last_played_at);


--
-- Name: interactions_user_id_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX interactions_user_id_song_id_index ON public.interactions USING btree (user_id, song_id);


--
-- Name: jobs_queue_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX jobs_queue_index ON public.jobs USING btree (queue);


--
-- Name: model_has_permissions_model_id_model_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_permissions_model_id_model_type_index ON public.model_has_permissions USING btree (model_id, model_type);


--
-- Name: model_has_roles_model_id_model_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX model_has_roles_model_id_model_type_index ON public.model_has_roles USING btree (model_id, model_type);


--
-- Name: organizations_owner_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX organizations_owner_id_index ON public.organizations USING btree (owner_id);


--
-- Name: passkeys_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX passkeys_user_id_index ON public.passkeys USING btree (user_id);


--
-- Name: password_resets_email_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX password_resets_email_index ON public.password_resets USING btree (email);


--
-- Name: password_resets_token_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX password_resets_token_index ON public.password_resets USING btree (token);


--
-- Name: personal_access_tokens_tokenable_type_tokenable_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX personal_access_tokens_tokenable_type_tokenable_id_index ON public.personal_access_tokens USING btree (tokenable_type, tokenable_id);


--
-- Name: playlist_collaboration_tokens_playlist_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_collaboration_tokens_playlist_id_index ON public.playlist_collaboration_tokens USING btree (playlist_id);


--
-- Name: playlist_folders_parent_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_folders_parent_id_index ON public.playlist_folders USING btree (parent_id);


--
-- Name: playlist_folders_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_folders_user_id_index ON public.playlist_folders USING btree (user_id);


--
-- Name: playlist_playlist_folder_playlist_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_playlist_folder_playlist_id_index ON public.playlist_playlist_folder USING btree (playlist_id);


--
-- Name: playlist_song_playlist_id_position_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_song_playlist_id_position_index ON public.playlist_song USING btree (playlist_id, "position");


--
-- Name: playlist_song_playlist_id_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_song_playlist_id_song_id_index ON public.playlist_song USING btree (playlist_id, song_id);


--
-- Name: playlist_song_position_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_song_position_index ON public.playlist_song USING btree ("position");


--
-- Name: playlist_song_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_song_song_id_index ON public.playlist_song USING btree (song_id);


--
-- Name: playlist_song_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_song_user_id_index ON public.playlist_song USING btree (user_id);


--
-- Name: playlist_user_playlist_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_user_playlist_id_index ON public.playlist_user USING btree (playlist_id);


--
-- Name: playlist_user_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX playlist_user_user_id_index ON public.playlist_user USING btree (user_id);


--
-- Name: plays_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX plays_song_id_index ON public.plays USING btree (song_id);


--
-- Name: plays_user_id_played_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX plays_user_id_played_at_index ON public.plays USING btree (user_id, played_at);


--
-- Name: podcast_user_podcast_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX podcast_user_podcast_id_index ON public.podcast_user USING btree (podcast_id);


--
-- Name: podcast_user_user_id_podcast_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX podcast_user_user_id_podcast_id_index ON public.podcast_user USING btree (user_id, podcast_id);


--
-- Name: podcasts_added_by_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX podcasts_added_by_index ON public.podcasts USING btree (added_by);


--
-- Name: queue_states_current_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX queue_states_current_song_id_index ON public.queue_states USING btree (current_song_id);


--
-- Name: queue_states_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX queue_states_user_id_index ON public.queue_states USING btree (user_id);


--
-- Name: radio_stations_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX radio_stations_user_id_index ON public.radio_stations USING btree (user_id);


--
-- Name: ratings_user_id_rateable_type_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX ratings_user_id_rateable_type_index ON public.ratings USING btree (user_id, rateable_type);


--
-- Name: role_has_permissions_role_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX role_has_permissions_role_id_index ON public.role_has_permissions USING btree (role_id);


--
-- Name: scanned_files_scan_id_path_hash_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX scanned_files_scan_id_path_hash_index ON public.scanned_files USING btree (scan_id, path_hash);


--
-- Name: songs_album_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_album_id_index ON public.songs USING btree (album_id);


--
-- Name: songs_album_id_is_public_owner_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_album_id_is_public_owner_id_index ON public.songs USING btree (album_id, is_public, owner_id);


--
-- Name: songs_album_name_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_album_name_index ON public.songs USING btree (album_name);


--
-- Name: songs_artist_id_album_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_artist_id_album_id_index ON public.songs USING btree (artist_id, album_id);


--
-- Name: songs_artist_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_artist_id_index ON public.songs USING btree (artist_id);


--
-- Name: songs_artist_name_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_artist_name_index ON public.songs USING btree (artist_name);


--
-- Name: songs_created_at_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_created_at_id_index ON public.songs USING btree (created_at, id);


--
-- Name: songs_folder_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_folder_id_index ON public.songs USING btree (folder_id);


--
-- Name: songs_is_public_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_is_public_index ON public.songs USING btree (is_public);


--
-- Name: songs_length_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_length_id_index ON public.songs USING btree (length, id);


--
-- Name: songs_lyrics_fulltext; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_lyrics_fulltext ON public.songs USING gin (to_tsvector('english'::regconfig, lyrics));


--
-- Name: songs_mbid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_mbid_index ON public.songs USING btree (mbid);


--
-- Name: songs_owner_id_hash_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_owner_id_hash_index ON public.songs USING btree (owner_id, hash);


--
-- Name: songs_owner_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_owner_id_index ON public.songs USING btree (owner_id);


--
-- Name: songs_path_hash_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_path_hash_index ON public.songs USING btree (path_hash);


--
-- Name: songs_podcast_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_podcast_id_index ON public.songs USING btree (podcast_id);


--
-- Name: songs_storage_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_storage_index ON public.songs USING btree (storage);


--
-- Name: songs_title_fulltext; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_title_fulltext ON public.songs USING gin (to_tsvector('english'::regconfig, (title)::text));


--
-- Name: songs_title_sort_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_title_sort_index ON public.songs USING btree (title_sort);


--
-- Name: songs_track_disc_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_track_disc_index ON public.songs USING btree (track, disc);


--
-- Name: songs_year_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX songs_year_id_index ON public.songs USING btree (year, id);


--
-- Name: themes_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX themes_user_id_index ON public.themes USING btree (user_id);


--
-- Name: transcodes_song_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX transcodes_song_id_index ON public.transcodes USING btree (song_id);


--
-- Name: users_invitation_token_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_invitation_token_index ON public.users USING btree (invitation_token);


--
-- Name: users_invited_by_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_invited_by_id_index ON public.users USING btree (invited_by_id);


--
-- Name: users_organization_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_organization_id_index ON public.users USING btree (organization_id);


--
-- Name: users_sso_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_sso_id_index ON public.users USING btree (sso_id);


--
-- Name: albums albums_artist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.albums
    ADD CONSTRAINT albums_artist_id_foreign FOREIGN KEY (artist_id) REFERENCES public.artists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: albums albums_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.albums
    ADD CONSTRAINT albums_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: artists artists_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.artists
    ADD CONSTRAINT artists_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: duplicate_uploads duplicate_uploads_existing_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.duplicate_uploads
    ADD CONSTRAINT duplicate_uploads_existing_song_id_foreign FOREIGN KEY (existing_song_id) REFERENCES public.songs(id) ON DELETE SET NULL;


--
-- Name: duplicate_uploads duplicate_uploads_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.duplicate_uploads
    ADD CONSTRAINT duplicate_uploads_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: embeds embeds_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.embeds
    ADD CONSTRAINT embeds_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: favorites favorites_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.favorites
    ADD CONSTRAINT favorites_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: folders folders_parent_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.folders
    ADD CONSTRAINT folders_parent_id_foreign FOREIGN KEY (parent_id) REFERENCES public.folders(id) ON DELETE CASCADE;


--
-- Name: genre_song genre_song_genre_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genre_song
    ADD CONSTRAINT genre_song_genre_id_foreign FOREIGN KEY (genre_id) REFERENCES public.genres(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: genre_song genre_song_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.genre_song
    ADD CONSTRAINT genre_song_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: hidden_songs hidden_songs_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hidden_songs
    ADD CONSTRAINT hidden_songs_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: hidden_songs hidden_songs_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hidden_songs
    ADD CONSTRAINT hidden_songs_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: interactions interactions_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interactions
    ADD CONSTRAINT interactions_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: interactions interactions_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interactions
    ADD CONSTRAINT interactions_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: model_has_permissions model_has_permissions_permission_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_permissions
    ADD CONSTRAINT model_has_permissions_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE CASCADE;


--
-- Name: model_has_roles model_has_roles_role_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.model_has_roles
    ADD CONSTRAINT model_has_roles_role_id_foreign FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: organizations organizations_owner_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_owner_id_foreign FOREIGN KEY (owner_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: passkeys passkeys_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.passkeys
    ADD CONSTRAINT passkeys_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_collaboration_tokens playlist_collaboration_tokens_playlist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_collaboration_tokens
    ADD CONSTRAINT playlist_collaboration_tokens_playlist_id_foreign FOREIGN KEY (playlist_id) REFERENCES public.playlists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_user playlist_collaborators_playlist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_user
    ADD CONSTRAINT playlist_collaborators_playlist_id_foreign FOREIGN KEY (playlist_id) REFERENCES public.playlists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_user playlist_collaborators_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_user
    ADD CONSTRAINT playlist_collaborators_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_folders playlist_folders_parent_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_folders
    ADD CONSTRAINT playlist_folders_parent_id_foreign FOREIGN KEY (parent_id) REFERENCES public.playlist_folders(id) ON UPDATE CASCADE ON DELETE SET NULL;


--
-- Name: playlist_folders playlist_folders_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_folders
    ADD CONSTRAINT playlist_folders_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_playlist_folder playlist_playlist_folder_folder_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_playlist_folder
    ADD CONSTRAINT playlist_playlist_folder_folder_id_foreign FOREIGN KEY (folder_id) REFERENCES public.playlist_folders(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_playlist_folder playlist_playlist_folder_playlist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_playlist_folder
    ADD CONSTRAINT playlist_playlist_folder_playlist_id_foreign FOREIGN KEY (playlist_id) REFERENCES public.playlists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_song playlist_song_playlist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_song
    ADD CONSTRAINT playlist_song_playlist_id_foreign FOREIGN KEY (playlist_id) REFERENCES public.playlists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_song playlist_song_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_song
    ADD CONSTRAINT playlist_song_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: playlist_song playlist_song_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.playlist_song
    ADD CONSTRAINT playlist_song_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: plays plays_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plays
    ADD CONSTRAINT plays_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: plays plays_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plays
    ADD CONSTRAINT plays_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: podcast_user podcast_user_podcast_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcast_user
    ADD CONSTRAINT podcast_user_podcast_id_foreign FOREIGN KEY (podcast_id) REFERENCES public.podcasts(id) ON DELETE CASCADE;


--
-- Name: podcast_user podcast_user_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcast_user
    ADD CONSTRAINT podcast_user_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: podcasts podcasts_added_by_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.podcasts
    ADD CONSTRAINT podcasts_added_by_foreign FOREIGN KEY (added_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: queue_states queue_states_current_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queue_states
    ADD CONSTRAINT queue_states_current_song_id_foreign FOREIGN KEY (current_song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE SET NULL;


--
-- Name: queue_states queue_states_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.queue_states
    ADD CONSTRAINT queue_states_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: radio_stations radio_stations_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.radio_stations
    ADD CONSTRAINT radio_stations_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: ratings ratings_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT ratings_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: role_has_permissions role_has_permissions_permission_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE CASCADE;


--
-- Name: role_has_permissions role_has_permissions_role_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_has_permissions
    ADD CONSTRAINT role_has_permissions_role_id_foreign FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: settings settings_organization_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.settings
    ADD CONSTRAINT settings_organization_id_foreign FOREIGN KEY (organization_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: song_analyses song_analyses_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.song_analyses
    ADD CONSTRAINT song_analyses_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: songs songs_album_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_album_id_foreign FOREIGN KEY (album_id) REFERENCES public.albums(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: songs songs_artist_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_artist_id_foreign FOREIGN KEY (artist_id) REFERENCES public.artists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: songs songs_folder_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_folder_id_foreign FOREIGN KEY (folder_id) REFERENCES public.folders(id) ON DELETE SET NULL;


--
-- Name: songs songs_owner_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_owner_id_foreign FOREIGN KEY (owner_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: songs songs_podcast_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.songs
    ADD CONSTRAINT songs_podcast_id_foreign FOREIGN KEY (podcast_id) REFERENCES public.podcasts(id) ON DELETE CASCADE;


--
-- Name: themes themes_user_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.themes
    ADD CONSTRAINT themes_user_id_foreign FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: transcodes transcodes_song_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.transcodes
    ADD CONSTRAINT transcodes_song_id_foreign FOREIGN KEY (song_id) REFERENCES public.songs(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: users users_invited_by_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_invited_by_id_foreign FOREIGN KEY (invited_by_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: users users_organization_id_foreign; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_organization_id_foreign FOREIGN KEY (organization_id) REFERENCES public.organizations(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--


