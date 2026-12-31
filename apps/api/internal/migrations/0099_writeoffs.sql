-- 0099_writeoffs: write off an invoice balance that will not be paid.
--
-- A write-off is a row in payments with kind 'write_off' for the invoice, so
-- every remaining-balance query that already subtracts invoice_payment rows
-- also subtracts the write-off once it is taught the new kind. The journal is
-- Dr bad debt expense / Cr receivable, never cash. The invoice gets status
-- 'written_off'; the money stays in the ledger and in the audit log.

alter table invoices drop constraint if exists invoices_status_check;
do $$
declare c record;
begin
  for c in
    select conname
    from pg_constraint
    where conrelid = 'invoices'::regclass
      and contype = 'c'
      and pg_get_constraintdef(oid) like '%status%'
  loop
    execute format('alter table invoices drop constraint %I', c.conname);
  end loop;
end $$;
alter table invoices
  add constraint invoices_status_check
  check (status in ('draft','sent','partial','paid','void','overdue','written_off'));

do $$
declare c record;
begin
  for c in
    select conname
    from pg_constraint
    where conrelid = 'payments'::regclass
      and contype = 'c'
      and (pg_get_constraintdef(oid) like '%invoice_payment%' or pg_get_constraintdef(oid) like '%kind%')
  loop
    execute format('alter table payments drop constraint %I', c.conname);
  end loop;
end $$;
alter table payments
  add constraint payments_kind_check
  check (kind in ('invoice_payment','bill_payment','write_off'));
alter table payments
  add constraint payments_kind_target_check
  check ((kind in ('invoice_payment','write_off') and invoice_id is not null and bill_id is null)
      or (kind = 'bill_payment' and bill_id is not null and invoice_id is null));
