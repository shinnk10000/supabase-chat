-- 0. Required extension
create extension if not exists pgcrypto;

-- 1. 완전 삭제 (종속성 순서 고려)
drop publication if exists supabase_realtime;
drop table if exists public.messages;

-- 2. 테이블 생성 (표준 데이터 타입 사용)
create table public.messages (
    id uuid primary key default gen_random_uuid(),
    room text not null,
    user_id text not null,
    body text not null,
    created_at timestamptz default now() not null
);

-- 3. 성능 최적화를 위한 인덱스 추가
-- 특정 룸의 메시지를 시간순으로 빠르게 조회하기 위한 결합 인덱스
create index if not exists idx_messages_room_created_at on public.messages (room, created_at);
-- 특정 사용자의 메시지를 빠르게 조회하기 위한 인덱스
-- create index if not exists idx_messages_user_id on public.messages (user_id);

-- 4. 실시간 기능 활성화
create publication supabase_realtime for table public.messages;

-- 4. 보안(RLS) 및 접근 정책 설정
alter table public.messages enable row level security;

create policy "Allow client access"
on public.messages for all
to anon, authenticated
using (true)
with check (true);