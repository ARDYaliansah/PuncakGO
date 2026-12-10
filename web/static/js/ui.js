/**
 * PuncakGo Interactive UI Runtime (cerminan runtime dari src/components/ui/)
 * Mengaktifkan:
 * - Menu drawer mobile pada Navbar
 * - Validasi non-blocking untuk 7 varian Form Input (Komponen 07)
 * - Toggle lihat/sembunyikan kata sandi
 * - Modal konfirmasi (termasuk konfirmasi wajib untuk tombol danger) & ESC/backdrop close
 * - Simulasi state loading tombol (Komponen 06)
 */
(function () {
  'use strict';

  var ICONS = {
    eye: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7-10-7-10-7Z" stroke="currentColor" stroke-width="2"/><circle cx="12" cy="12" r="3" stroke="currentColor" stroke-width="2"/></svg>',
    eyeOff: '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.2A10.7 10.7 0 0 1 12 5c6.4 0 10 7 10 7a18.5 18.5 0 0 1-3.3 4.3M6.6 6.6A18.2 18.2 0 0 0 2 12s3.6 7 10 7a9.7 9.7 0 0 0 4.4-1" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>',
    menu: '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>',
    close: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>',
    spinner: '<svg class="pg-spinner" width="16" height="16" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke="currentColor" stroke-opacity="0.25" stroke-width="3"/><path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="3" stroke-linecap="round"/></svg>'
  };

  var DEFAULT_LABELS = {
    nama_pengguna: 'Nama lengkap',
    email: 'Email',
    nomor_telepon: 'Nomor telepon',
    tanggal_kunjungan: 'Tanggal kunjungan',
    jumlah_tiket: 'Jumlah tiket',
    pencarian_wisata: 'Pencarian wisata',
    kata_sandi: 'Kata sandi'
  };

  var VALID_MESSAGES = {
    nama_pengguna: 'Nama lengkap sudah sesuai.',
    email: 'Format alamat email sudah valid.',
    nomor_telepon: 'Nomor telepon siap dihubungi.',
    tanggal_kunjungan: 'Tanggal kunjungan tersedia.',
    jumlah_tiket: 'Jumlah tiket valid.',
    pencarian_wisata: 'Kata kunci pencarian siap digunakan.',
    kata_sandi: 'Panjang kata sandi sudah memenuhi syarat.'
  };

  function validateInputValue(variant, rawValue, required) {
    var value = (rawValue || '').trim();
    if (value === '') {
      if (!required) {
        return { state: 'idle', message: '' };
      }
      var label = DEFAULT_LABELS[variant] || 'Isian ini';
      return { state: 'error', message: 'Kesalahan: ' + label + ' wajib diisi.' };
    }

    switch (variant) {
      case 'nama_pengguna':
        if (value.length < 3) {
          return { state: 'error', message: 'Kesalahan: Masukkan minimal 3 karakter.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.nama_pengguna };

      case 'email':
        if (!/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(value)) {
          return { state: 'error', message: 'Kesalahan: Masukkan alamat email yang valid (contoh: nama@email.id).' };
        }
        return { state: 'valid', message: VALID_MESSAGES.email };

      case 'nomor_telepon': {
        var digits = value.replace(/[\s\-()+]/g, '');
        if (!/^\d{10,13}$/.test(digits)) {
          return { state: 'error', message: 'Kesalahan: Nomor telepon harus 10–13 digit.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.nomor_telepon };
      }

      case 'tanggal_kunjungan': {
        var parsed = new Date(value + 'T00:00:00');
        if (isNaN(parsed.getTime())) {
          return { state: 'error', message: 'Kesalahan: Pilih tanggal kunjungan yang valid.' };
        }
        var today = new Date();
        today.setHours(0, 0, 0, 0);
        if (parsed < today) {
          return { state: 'error', message: 'Kesalahan: Pilih tanggal kunjungan hari ini atau mendatang.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.tanggal_kunjungan };
      }

      case 'jumlah_tiket': {
        var num = Number(value);
        if (!Number.isInteger(num) || num < 1) {
          return { state: 'error', message: 'Kesalahan: Jumlah tiket minimal 1.' };
        }
        if (num > 100) {
          return { state: 'error', message: 'Kesalahan: Pemesanan di atas 100 tiket silakan hubungi pengelola via WhatsApp.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.jumlah_tiket };
      }

      case 'pencarian_wisata':
        if (value.length < 2) {
          return { state: 'error', message: 'Kesalahan: Masukkan minimal 2 karakter pencarian.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.pencarian_wisata };

      case 'kata_sandi':
        if (value.length < 8) {
          return { state: 'error', message: 'Kesalahan: Kata sandi minimal 8 karakter.' };
        }
        return { state: 'valid', message: VALID_MESSAGES.kata_sandi };

      default:
        return { state: 'idle', message: '' };
    }
  }

  function bindNavbar() {
    document.querySelectorAll('[data-pg-nav-toggle]').forEach(function (toggle) {
      toggle.addEventListener('click', function () {
        var targetId = toggle.getAttribute('data-pg-nav-toggle');
        var drawer = targetId ? document.getElementById(targetId) : null;
        if (!drawer) return;
        var isOpen = !drawer.hidden;
        drawer.hidden = isOpen;
        toggle.setAttribute('aria-expanded', String(!isOpen));
        toggle.setAttribute('aria-label', isOpen ? 'Buka menu navigasi' : 'Tutup menu navigasi');
        toggle.innerHTML = isOpen ? ICONS.menu : ICONS.close;
      });
    });
  }

  function bindFormInputs() {
    document.querySelectorAll('input[data-pg-input]').forEach(function (input) {
      var variant = input.getAttribute('data-pg-input');
      if (!variant) return;

      function applyValidation(showEmptyError) {
        var feedbackEl = document.getElementById(input.id + '-feedback');
        var helperText = input.getAttribute('data-pg-helper') || '';

        if (!showEmptyError && input.value.trim() === '') {
          input.classList.remove('is-error', 'is-valid');
          input.removeAttribute('aria-invalid');
          if (feedbackEl) {
            feedbackEl.className = 'pg-field-feedback';
            feedbackEl.textContent = helperText;
          }
          return;
        }

        var result = validateInputValue(variant, input.value, input.required);
        input.classList.toggle('is-error', result.state === 'error');
        input.classList.toggle('is-valid', result.state === 'valid');

        if (result.state === 'error') {
          input.setAttribute('aria-invalid', 'true');
        } else {
          input.removeAttribute('aria-invalid');
        }

        if (feedbackEl) {
          if (result.state === 'error') {
            feedbackEl.className = 'pg-field-feedback is-error';
            feedbackEl.textContent = result.message;
          } else if (result.state === 'valid') {
            feedbackEl.className = 'pg-field-feedback is-valid';
            feedbackEl.textContent = result.message;
          } else {
            feedbackEl.className = 'pg-field-feedback';
            feedbackEl.textContent = helperText;
          }
        }
      }

      input.addEventListener('blur', function () {
        input.setAttribute('data-pg-touched', 'true');
        applyValidation(true);
      });

      input.addEventListener('input', function () {
        if (input.getAttribute('data-pg-touched') === 'true' || input.value.trim() !== '') {
          applyValidation(false);
        }
      });
    });

    document.querySelectorAll('[data-pg-toggle-password]').forEach(function (toggle) {
      toggle.addEventListener('click', function () {
        var targetId = toggle.getAttribute('data-pg-toggle-password');
        var target = targetId ? document.getElementById(targetId) : null;
        if (!target) return;
        var showing = target.type === 'text';
        target.type = showing ? 'password' : 'text';
        toggle.setAttribute('aria-pressed', String(!showing));
        toggle.setAttribute('aria-label', showing ? 'Tampilkan kata sandi' : 'Sembunyikan kata sandi');
        toggle.innerHTML = showing ? ICONS.eye : ICONS.eyeOff;
      });
    });
  }

  function openModal(modalId) {
    var modal = document.getElementById(modalId);
    if (!modal) return;
    modal.hidden = false;
    modal.classList.add('is-open');
    document.body.classList.add('pg-modal-open');
    var dialog = modal.querySelector('.pg-modal-dialog');
    if (dialog) dialog.focus();
  }

  function closeModal(modalId) {
    var modal = document.getElementById(modalId);
    if (!modal) return;
    modal.classList.remove('is-open');
    modal.hidden = true;
    document.body.classList.remove('pg-modal-open');
  }

  function bindModals() {
    document.querySelectorAll('[data-pg-open-modal]').forEach(function (trigger) {
      trigger.addEventListener('click', function () {
        var targetId = trigger.getAttribute('data-pg-open-modal');
        if (!targetId) return;
        var modal = document.getElementById(targetId);
        if (modal) {
          var customTitle = trigger.getAttribute('data-pg-confirm-title');
          var customMsg = trigger.getAttribute('data-pg-confirm-message');
          if (customTitle) {
            var titleEl = modal.querySelector('#' + targetId + '-title');
            if (titleEl) titleEl.textContent = customTitle;
          }
          if (customMsg) {
            var descEl = modal.querySelector('#' + targetId + '-desc');
            if (descEl) descEl.textContent = customMsg;
          }
        }
        openModal(targetId);
      });
    });

    document.querySelectorAll('[data-pg-close-modal]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var targetId = btn.getAttribute('data-pg-close-modal');
        if (targetId) closeModal(targetId);
      });
    });

    document.querySelectorAll('.pg-modal-backdrop').forEach(function (backdrop) {
      backdrop.addEventListener('click', function (event) {
        if (event.target === backdrop) {
          closeModal(backdrop.id);
        }
      });
      backdrop.querySelectorAll('.pg-modal-close-trigger').forEach(function (btn) {
        btn.addEventListener('click', function () {
          closeModal(backdrop.id);
        });
      });
    });

    document.addEventListener('keydown', function (event) {
      if (event.key !== 'Escape') return;
      document.querySelectorAll('.pg-modal-backdrop.is-open').forEach(function (modal) {
        closeModal(modal.id);
      });
    });
  }

  function bindLoadingDemos() {
    document.querySelectorAll('[data-pg-demo-loading]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        if (btn.disabled) return;
        var original = btn.innerHTML;
        var loadingLabel = btn.getAttribute('data-pg-demo-loading') || 'Memproses pembayaran...';
        btn.disabled = true;
        btn.setAttribute('aria-busy', 'true');
        btn.classList.add('pg-btn--loading');
        btn.innerHTML = ICONS.spinner + '<span>' + loadingLabel + '</span>';

        setTimeout(function () {
          btn.disabled = false;
          btn.removeAttribute('aria-busy');
          btn.classList.remove('pg-btn--loading');
          btn.innerHTML = original;
        }, 1800);
      });
    });
  }

  function formatRupiah(amount) {
    if (!amount || amount <= 0) return 'Rp 0';
    return 'Rp ' + Number(amount).toLocaleString('id-ID');
  }

  function bindFacilityCatalog() {
    var searchInput = document.querySelector('[data-pg-facility-search]');
    var chips = document.querySelectorAll('[data-pg-filter]');
    var items = document.querySelectorAll('[data-pg-facility-item]');
    var emptyBox = document.querySelector('[data-pg-facility-empty]');
    var resetBtn = document.querySelector('[data-pg-filter-reset]');
    if (!items.length) return;

    var activeFilter = 'ALL';

    function applyFilter() {
      var keyword = searchInput ? searchInput.value.trim().toLowerCase() : '';
      var visibleCount = 0;

      items.forEach(function (card) {
        var group = card.getAttribute('data-pg-group') || '';
        var haystack = (card.getAttribute('data-pg-search') || '').toLowerCase();
        var matchGroup = activeFilter === 'ALL' || group === activeFilter;
        var matchSearch = keyword === '' || haystack.indexOf(keyword) !== -1;
        var visible = matchGroup && matchSearch;
        card.hidden = !visible;
        if (visible) visibleCount++;
      });

      if (emptyBox) {
        emptyBox.hidden = visibleCount > 0;
      }
    }

    if (searchInput) {
      searchInput.addEventListener('input', applyFilter);
    }

    chips.forEach(function (chip) {
      chip.addEventListener('click', function () {
        activeFilter = chip.getAttribute('data-pg-filter') || 'ALL';
        chips.forEach(function (c) {
          c.classList.toggle('is-active', c === chip);
        });
        applyFilter();
      });
    });

    if (resetBtn) {
      resetBtn.addEventListener('click', function () {
        activeFilter = 'ALL';
        if (searchInput) searchInput.value = '';
        chips.forEach(function (c) {
          c.classList.toggle('is-active', c.getAttribute('data-pg-filter') === 'ALL');
        });
        applyFilter();
      });
    }
  }

  function bindBookingCalculator() {
    var form = document.getElementById('booking-form');
    if (!form) return;

    var regulerPrice = Number(form.getAttribute('data-price-reguler') || '10000');
    var paketPrice = Number(form.getAttribute('data-price-paket') || '35000');

    var qtyInput = document.getElementById('booking-jumlah');
    var dateInput = document.getElementById('booking-tanggal');
    var typeRadios = form.querySelectorAll('input[name="jenis_tiket"]');

    var elType = document.getElementById('summary-ticket-type');
    var elDate = document.getElementById('summary-date');
    var elUnit = document.getElementById('summary-unit-price');
    var elQty = document.getElementById('summary-qty');
    var elTotal = document.getElementById('summary-total');

    function recalculate() {
      var selected = 'REGULER';
      typeRadios.forEach(function (r) {
        if (r.checked) selected = r.value;
      });
      var qty = Math.max(1, parseInt(qtyInput ? qtyInput.value : '1', 10) || 1);
      var unit = selected === 'PAKET' ? paketPrice : regulerPrice;
      var total = unit * qty;

      if (elType) elType.textContent = selected === 'PAKET' ? 'Tiket Paket Wisata' : 'Tiket Reguler';
      if (elDate && dateInput) elDate.textContent = dateInput.value || '-';
      if (elUnit) elUnit.textContent = formatRupiah(unit);
      if (elQty) elQty.textContent = qty + ' tiket';
      if (elTotal) elTotal.textContent = formatRupiah(total);
    }

    typeRadios.forEach(function (r) {
      r.addEventListener('change', recalculate);
    });
    if (qtyInput) qtyInput.addEventListener('input', recalculate);
    if (dateInput) dateInput.addEventListener('change', recalculate);
    recalculate();
  }

  function bindCopyButtons() {
    document.querySelectorAll('[data-pg-copy]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var text = btn.getAttribute('data-pg-copy') || '';
        if (!text) return;

        function markCopied() {
          var original = btn.textContent;
          btn.textContent = 'Tersalin!';
          setTimeout(function () {
            btn.textContent = original;
          }, 1500);
        }

        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(text).then(markCopied).catch(markCopied);
        } else {
          var tmp = document.createElement('textarea');
          tmp.value = text;
          document.body.appendChild(tmp);
          tmp.select();
          document.execCommand('copy');
          document.body.removeChild(tmp);
          markCopied();
        }
      });
    });
  }

  function bindSubmitLoading() {
    document.querySelectorAll('form').forEach(function (form) {
      var submitBtn = form.querySelector('button[type="submit"][data-pg-submit-loading]');
      if (!submitBtn) return;
      form.addEventListener('submit', function () {
        var loadingLabel = submitBtn.getAttribute('data-pg-submit-loading') || 'Memproses...';
        submitBtn.disabled = true;
        submitBtn.setAttribute('aria-busy', 'true');
        submitBtn.classList.add('pg-btn--loading');
        submitBtn.innerHTML = ICONS.spinner + '<span>' + loadingLabel + '</span>';
      });
    });
  }

  function bindAdminModals() {
    var detailTriggers = document.querySelectorAll('[data-pg-booking-detail]');
    if (detailTriggers.length) {
      var activeCode = '';
      detailTriggers.forEach(function (btn) {
        btn.addEventListener('click', function () {
          activeCode = btn.getAttribute('data-kode') || '';
          var nama = btn.getAttribute('data-nama') || '-';
          var email = btn.getAttribute('data-email') || '-';
          var telepon = btn.getAttribute('data-telepon') || '-';
          var tanggal = btn.getAttribute('data-tanggal') || '-';
          var jenis = btn.getAttribute('data-jenis') || '-';
          var jumlah = btn.getAttribute('data-jumlah') || '1';
          var total = btn.getAttribute('data-total') || '-';
          var metode = btn.getAttribute('data-metode') || '-';
          var status = btn.getAttribute('data-status') || '';
          var statusLabel = btn.getAttribute('data-status-label') || status;
          var bukti = btn.getAttribute('data-bukti') || '';
          var catatan = btn.getAttribute('data-catatan') || 'Tidak ada catatan.';

          var setText = function (id, val) {
            var el = document.getElementById(id);
            if (el) el.textContent = val;
          };

          setText('detail-kode', activeCode);
          setText('detail-nama', nama);
          setText('detail-kontak', telepon + ' · ' + email);
          setText('detail-tanggal', tanggal);
          setText('detail-tiket', jenis + ' (' + jumlah + 'x) · ' + total);
          setText('detail-metode', metode);
          setText('detail-catatan', catatan || 'Tidak ada catatan.');

          var badge = document.getElementById('detail-status-badge');
          if (badge) {
            badge.textContent = statusLabel;
            var badgeClass = 'pg-badge pg-badge--neutral';
            if (status === 'MENUNGGU_BAYAR') badgeClass = 'pg-badge pg-badge--information';
            if (status === 'MENUNGGU_VERIFIKASI') badgeClass = 'pg-badge pg-badge--warning';
            if (status === 'TERKONFIRMASI') badgeClass = 'pg-badge pg-badge--success';
            if (status === 'DIBATALKAN') badgeClass = 'pg-badge pg-badge--danger';
            badge.className = badgeClass;
          }

          var buktiWrap = document.getElementById('detail-bukti-wrap');
          if (buktiWrap) {
            buktiWrap.innerHTML = '';
            if (bukti) {
              var link = document.createElement('a');
              link.href = bukti;
              link.target = '_blank';
              link.rel = 'noopener noreferrer';
              link.className = 'pg-inline-link';
              link.textContent = 'Buka file bukti bayar di tab baru';

              var img = document.createElement('img');
              img.src = bukti;
              img.alt = 'Bukti pembayaran ' + activeCode;
              img.className = 'pg-proof-preview';
              img.onerror = function () { img.style.display = 'none'; };

              buktiWrap.appendChild(img);
              buktiWrap.appendChild(document.createElement('br'));
              buktiWrap.appendChild(link);
            } else {
              var empty = document.createElement('span');
              empty.className = 'type-caption text-secondary';
              empty.textContent = 'Belum ada bukti pembayaran yang diunggah wisatawan.';
              buktiWrap.appendChild(empty);
            }
          }

          var actionUrl = '/admin/pemesanan/' + encodeURIComponent(activeCode) + '/status';
          var fConfirm = document.getElementById('form-confirm-booking');
          var fComplete = document.getElementById('form-complete-booking');
          var fCancel = document.getElementById('form-cancel-booking');
          if (fConfirm) fConfirm.setAttribute('action', actionUrl);
          if (fComplete) fComplete.setAttribute('action', actionUrl);
          if (fCancel) fCancel.setAttribute('action', actionUrl);
          setText('cancel-target-kode', activeCode);

          openModal('modal-booking-detail');
        });
      });

      var cancelTrigger = document.getElementById('detail-cancel-trigger');
      if (cancelTrigger) {
        cancelTrigger.addEventListener('click', function () {
          closeModal('modal-booking-detail');
          openModal('modal-confirm-cancel-booking');
        });
      }
    }

    document.querySelectorAll('[data-pg-edit-facility]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var id = btn.getAttribute('data-id') || '';
        var form = document.getElementById('form-edit-facility');
        if (form) form.setAttribute('action', '/admin/konten/fasilitas/' + encodeURIComponent(id) + '/edit');
        var setVal = function (elId, val) {
          var el = document.getElementById(elId);
          if (el) el.value = val;
        };
        setVal('edit-fac-nama', btn.getAttribute('data-nama') || '');
        setVal('edit-fac-kat', btn.getAttribute('data-kategori') || 'DAYA_TARIK');
        setVal('edit-fac-harga', btn.getAttribute('data-harga') || '0');
        setVal('edit-fac-jam', btn.getAttribute('data-jam') || '');
        setVal('edit-fac-urutan', btn.getAttribute('data-urutan') || '1');
        setVal('edit-fac-status', btn.getAttribute('data-tersedia') || '1');
        setVal('edit-fac-desc', btn.getAttribute('data-deskripsi') || '');
        openModal('modal-edit-facility');
      });
    });

    document.querySelectorAll('[data-pg-delete-facility]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var id = btn.getAttribute('data-id') || '';
        var nama = btn.getAttribute('data-nama') || '';
        var form = document.getElementById('form-delete-facility');
        if (form) form.setAttribute('action', '/admin/konten/fasilitas/' + encodeURIComponent(id) + '/hapus');
        var label = document.getElementById('delete-facility-name');
        if (label) label.textContent = nama;
        openModal('modal-delete-facility');
      });
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    bindNavbar();
    bindFormInputs();
    bindModals();
    bindLoadingDemos();
    bindFacilityCatalog();
    bindBookingCalculator();
    bindCopyButtons();
    bindSubmitLoading();
    bindAdminModals();
  });

  window.PuncakGoUI = {
    openModal: openModal,
    closeModal: closeModal,
    validateInputValue: validateInputValue
  };
})();
