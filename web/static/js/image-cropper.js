(function () {
  'use strict';

  function ready(fn) {
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', fn);
    else fn();
  }

  ready(function () {
    var modal = document.getElementById('image-crop-modal');
    if (!modal || !window.File || !window.FileReader || !window.DataTransfer) return;

    var canvas = document.getElementById('image-crop-canvas');
    var ctx = canvas.getContext('2d');
    var title = document.getElementById('image-crop-title');
    var progress = document.getElementById('image-crop-progress');
    var zoomInput = document.getElementById('image-crop-zoom');
    var zoomValue = document.getElementById('image-crop-zoom-value');
    var useButton = document.getElementById('image-crop-use');
    var rotateButton = document.getElementById('image-crop-rotate');
    var state = null;
    var pointers = new Map();
    var lastPoint = null;
    var pinchStart = null;
    var priorOverflow = '';
    var priorFocus = null;

    function text(name, fallback) {
      return modal.dataset[name] || fallback;
    }

    function parseAspect(value, fallback) {
      if (!value) return fallback;
      if (value.indexOf('/') !== -1) {
        var parts = value.split('/');
        var left = Number(parts[0]);
        var right = Number(parts[1]);
        return left > 0 && right > 0 ? left / right : fallback;
      }
      var parsed = Number(value);
      return parsed > 0 ? parsed : fallback;
    }

    function configFor(input) {
      var kind = input.dataset.imageKind || (input.name.toLowerCase().indexOf('logo') !== -1 ? 'logo' : 'photo');
      var isLogo = kind === 'logo';
      var isBanner = input.id === 'banner-file' || kind === 'banner';
      var isProduct = input.name === 'images' || kind === 'product';
      var width = Number(input.dataset.cropWidth) || (isLogo ? 1000 : (isBanner ? 1600 : (isProduct ? 1200 : 1280)));
      var height = Number(input.dataset.cropHeight) || (isLogo ? 1000 : (isBanner ? 900 : (isProduct ? 900 : 720)));
      return {
        kind: kind,
        isLogo: isLogo,
        camera: !isLogo && input.dataset.camera !== 'false',
        width: width,
        height: height,
        aspect: parseAspect(input.dataset.cropAspect, width / height),
        mime: isLogo ? 'image/png' : 'image/jpeg',
        quality: isLogo ? undefined : 0.88
      };
    }

    function setFiles(input, files) {
      var transfer = new DataTransfer();
      files.forEach(function (file) { transfer.items.add(file); });
      input.files = transfer.files;
      input._croppedFiles = files.slice();
    }

    function restoreCommittedFiles() {
      if (!state) return;
      setFiles(state.input, state.committed);
      if (state.cameraInput) state.cameraInput.value = '';
    }

    function updateReady(input) {
      var status = input._cropStatus;
      if (!status) return;
      var count = input.files ? input.files.length : 0;
      status.hidden = count === 0;
      status.textContent = count > 1 ? text('ready', 'Cropped and ready') + ' · ' + count : text('ready', 'Cropped and ready');
    }

    function actionIcon(kind) {
      if (kind === 'camera') {
        return '<svg class="image-crop-action-icon" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M14.5 5 16 7h3a2 2 0 0 1 2 2v8.5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2h3l1.5-2h5Z"/><circle cx="12" cy="13" r="3.5"/></svg>';
      }
      return '<svg class="image-crop-action-icon" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2.5"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-4.5-4.5L6 21"/></svg>';
    }

    function decorate(input) {
      if (input.dataset.cropEnhanced === '1' || input.dataset.crop === 'off') return;
      if ((input.getAttribute('accept') || '').toLowerCase().indexOf('image') === -1) return;
      input.dataset.cropEnhanced = '1';
      input._croppedFiles = [];
      input.classList.add('image-crop-source');

      var cfg = configFor(input);
      var actions = document.createElement('span');
      actions.className = 'image-crop-actions';

      var status = document.createElement('span');
      status.className = 'image-crop-ready';
      status.hidden = true;
      actions.appendChild(status);
      input._cropStatus = status;

      var galleryButton = document.createElement('button');
      galleryButton.type = 'button';
      galleryButton.className = 'image-crop-picker';
      galleryButton.innerHTML = actionIcon('gallery') + '<span></span>';
      galleryButton.lastChild.textContent = text('gallery', 'Choose photo');
      galleryButton.setAttribute('aria-label', text('gallery', 'Choose photo'));
      galleryButton.addEventListener('click', function () {
        input.click();
      });
      actions.insertBefore(galleryButton, status);

      if (cfg.camera) {
        var camera = document.createElement('input');
        camera.type = 'file';
        camera.accept = 'image/jpeg,image/png,image/webp';
        camera.capture = 'environment';
        camera.hidden = true;
        camera.tabIndex = -1;
        camera.setAttribute('aria-hidden', 'true');
        camera.dataset.cropCameraSource = '1';

        var cameraButton = document.createElement('button');
        cameraButton.type = 'button';
        cameraButton.className = 'image-crop-camera';
        cameraButton.innerHTML = actionIcon('camera') + '<span></span>';
        cameraButton.lastChild.textContent = text('camera', 'Take photo');
        cameraButton.setAttribute('aria-label', text('camera', 'Take photo'));
        cameraButton.addEventListener('click', function () {
          camera.value = '';
          camera.click();
        });
        camera.addEventListener('change', function () {
          var files = Array.prototype.slice.call(camera.files || []);
          if (files.length) beginBatch(input, files, !!input.multiple, camera);
        });
        actions.insertBefore(cameraButton, status);
        actions.appendChild(camera);
      }

      input.insertAdjacentElement('afterend', actions);
      input.addEventListener('change', function (event) {
        if (input.dataset.cropBypass === '1') {
          delete input.dataset.cropBypass;
          updateReady(input);
          return;
        }
        var files = Array.prototype.slice.call(input.files || []);
        if (!files.length) {
          input._croppedFiles = [];
          updateReady(input);
          return;
        }
        event.preventDefault();
        event.stopImmediatePropagation();
        beginBatch(input, files, false, null);
      }, true);
    }

    function beginBatch(input, files, append, cameraInput) {
      var accepted = files.filter(function (file) {
        return /^image\/(jpeg|png|webp)$/i.test(file.type);
      });
      if (accepted.length !== files.length || accepted.length === 0) {
        if (!append) setFiles(input, input._croppedFiles || []);
        window.alert(text('errorType', 'Please choose a JPG, PNG or WebP image.'));
        return;
      }

      var committed = (input._croppedFiles || []).slice();
      state = {
        input: input,
        cameraInput: cameraInput,
        config: configFor(input),
        files: accepted,
        committed: committed,
        append: append && input.multiple,
        cropped: [],
        index: 0,
        image: new Image(),
        sourceURL: '',
        zoom: 1,
        baseScale: 1,
        offsetX: 0,
        offsetY: 0
      };
      priorOverflow = document.body.style.overflow;
      priorFocus = document.activeElement;
      document.body.style.overflow = 'hidden';
      modal.hidden = false;
      title.textContent = input.dataset.cropTitle || text('title', 'Crop your photo');
      openCurrentFile();
    }

    function formatProgress(current, total) {
      var pattern = text('progress', 'Photo %d of %d');
      return pattern.replace('%d', String(current)).replace('%d', String(total));
    }

    function openCurrentFile() {
      if (!state) return;
      if (state.sourceURL) URL.revokeObjectURL(state.sourceURL);
      state.sourceURL = URL.createObjectURL(state.files[state.index]);
      progress.textContent = formatProgress(state.index + 1, state.files.length);
      state.image = new Image();
      state.image.onload = function () {
        resetViewport();
        useButton.disabled = false;
        useButton.focus();
      };
      state.image.onerror = function () {
        window.alert(text('errorOpen', 'This photo could not be opened. Please choose another one.'));
        cancelBatch();
      };
      state.image.src = state.sourceURL;
    }

    function resetViewport() {
      if (!state || !state.image.naturalWidth) return;
      canvas.width = 960;
      canvas.height = Math.round(canvas.width / state.config.aspect);
      state.baseScale = Math.max(canvas.width / state.image.naturalWidth, canvas.height / state.image.naturalHeight);
      state.zoom = 1;
      state.offsetX = 0;
      state.offsetY = 0;
      zoomInput.value = '100';
      zoomValue.value = '100%';
      zoomValue.textContent = '100%';
      draw();
    }

    function clampPosition() {
      var width = state.image.naturalWidth * state.baseScale * state.zoom;
      var height = state.image.naturalHeight * state.baseScale * state.zoom;
      var maxX = Math.max(0, (width - canvas.width) / 2);
      var maxY = Math.max(0, (height - canvas.height) / 2);
      state.offsetX = Math.max(-maxX, Math.min(maxX, state.offsetX));
      state.offsetY = Math.max(-maxY, Math.min(maxY, state.offsetY));
    }

    function geometry() {
      var width = state.image.naturalWidth * state.baseScale * state.zoom;
      var height = state.image.naturalHeight * state.baseScale * state.zoom;
      return {
        width: width,
        height: height,
        x: (canvas.width - width) / 2 + state.offsetX,
        y: (canvas.height - height) / 2 + state.offsetY
      };
    }

    function draw() {
      if (!state || !state.image.naturalWidth) return;
      clampPosition();
      var g = geometry();
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      if (state.config.mime === 'image/jpeg') {
        ctx.fillStyle = '#ffffff';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
      }
      ctx.drawImage(state.image, g.x, g.y, g.width, g.height);
    }

    function setZoom(next) {
      if (!state) return;
      state.zoom = Math.max(1, Math.min(3, next));
      var value = Math.round(state.zoom * 100);
      zoomInput.value = String(value);
      zoomValue.value = value + '%';
      zoomValue.textContent = value + '%';
      draw();
    }

    function rotateImage() {
      if (!state || !state.image.naturalWidth) return;
      var source = state.image;
      var rotated = document.createElement('canvas');
      rotated.width = source.naturalHeight;
      rotated.height = source.naturalWidth;
      var rotatedCtx = rotated.getContext('2d');
      rotatedCtx.translate(rotated.width / 2, rotated.height / 2);
      rotatedCtx.rotate(Math.PI / 2);
      rotatedCtx.drawImage(source, -source.naturalWidth / 2, -source.naturalHeight / 2);
      var next = new Image();
      next.onload = function () {
        state.image = next;
        resetViewport();
      };
      next.src = rotated.toDataURL('image/png');
    }

    function finishCurrent() {
      if (!state) return;
      useButton.disabled = true;
      var output = document.createElement('canvas');
      output.width = state.config.width;
      output.height = state.config.height;
      var outputCtx = output.getContext('2d');
      if (state.config.mime === 'image/jpeg') {
        outputCtx.fillStyle = '#ffffff';
        outputCtx.fillRect(0, 0, output.width, output.height);
      }
      var g = geometry();
      var scaleX = output.width / canvas.width;
      var scaleY = output.height / canvas.height;
      outputCtx.drawImage(state.image, g.x * scaleX, g.y * scaleY, g.width * scaleX, g.height * scaleY);
      output.toBlob(function (blob) {
        useButton.disabled = false;
        if (!blob || !state) {
          window.alert(text('errorSave', 'The cropped photo could not be prepared. Please try again.'));
          return;
        }
        var original = state.files[state.index];
        var baseName = (original.name || 'photo').replace(/\.[^.]+$/, '').replace(/[^a-zA-Z0-9_-]+/g, '-');
        var extension = state.config.mime === 'image/png' ? '.png' : '.jpg';
        state.cropped.push(new File(
          [blob],
          baseName + '-cropped-' + state.config.width + 'x' + state.config.height + extension,
          { type: state.config.mime, lastModified: Date.now() }
        ));
        state.index += 1;
        if (state.index < state.files.length) {
          openCurrentFile();
          return;
        }
        commitBatch();
      }, state.config.mime, state.config.quality);
    }

    function commitBatch() {
      var input = state.input;
      var nextFiles = state.append ? state.committed.concat(state.cropped) : state.cropped.slice();
      if (!input.multiple && nextFiles.length > 1) nextFiles = [nextFiles[nextFiles.length - 1]];
      setFiles(input, nextFiles);
      input.dataset.cropBypass = '1';
      closeModal();
      input.dispatchEvent(new Event('change', { bubbles: true }));
    }

    function closeModal() {
      if (state && state.sourceURL) URL.revokeObjectURL(state.sourceURL);
      if (state && state.cameraInput) state.cameraInput.value = '';
      modal.hidden = true;
      document.body.style.overflow = priorOverflow;
      pointers.clear();
      lastPoint = null;
      pinchStart = null;
      state = null;
      if (priorFocus && priorFocus.focus) priorFocus.focus();
    }

    function cancelBatch() {
      restoreCommittedFiles();
      closeModal();
    }

    zoomInput.addEventListener('input', function () {
      setZoom(Number(zoomInput.value) / 100);
    });
    useButton.addEventListener('click', finishCurrent);
    rotateButton.addEventListener('click', rotateImage);
    document.getElementById('image-crop-close').addEventListener('click', cancelBatch);
    document.getElementById('image-crop-cancel').addEventListener('click', cancelBatch);
    modal.addEventListener('click', function (event) {
      if (event.target === modal) cancelBatch();
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape' && !modal.hidden) cancelBatch();
    });

    canvas.addEventListener('pointerdown', function (event) {
      if (!state) return;
      event.preventDefault();
      canvas.setPointerCapture(event.pointerId);
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      if (pointers.size === 1) lastPoint = { x: event.clientX, y: event.clientY };
      if (pointers.size === 2) {
        var points = Array.from(pointers.values());
        pinchStart = {
          distance: Math.hypot(points[0].x - points[1].x, points[0].y - points[1].y),
          zoom: state.zoom
        };
      }
    });
    canvas.addEventListener('pointermove', function (event) {
      if (!state || !pointers.has(event.pointerId)) return;
      event.preventDefault();
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      if (pointers.size === 2 && pinchStart) {
        var points = Array.from(pointers.values());
        var distance = Math.hypot(points[0].x - points[1].x, points[0].y - points[1].y);
        if (pinchStart.distance > 0) setZoom(pinchStart.zoom * distance / pinchStart.distance);
        return;
      }
      if (pointers.size === 1 && lastPoint) {
        var rect = canvas.getBoundingClientRect();
        state.offsetX += (event.clientX - lastPoint.x) * canvas.width / rect.width;
        state.offsetY += (event.clientY - lastPoint.y) * canvas.height / rect.height;
        lastPoint = { x: event.clientX, y: event.clientY };
        draw();
      }
    });
    function endPointer(event) {
      pointers.delete(event.pointerId);
      pinchStart = null;
      if (pointers.size === 1) {
        var point = Array.from(pointers.values())[0];
        lastPoint = { x: point.x, y: point.y };
      } else lastPoint = null;
    }
    canvas.addEventListener('pointerup', endPointer);
    canvas.addEventListener('pointercancel', endPointer);

    function decorateWithin(root) {
      if (root.matches && root.matches('input[type="file"][accept*="image"]')) decorate(root);
      if (root.querySelectorAll) root.querySelectorAll('input[type="file"][accept*="image"]').forEach(decorate);
    }
    decorateWithin(document);
    document.body.addEventListener('htmx:afterSwap', function (event) {
      decorateWithin(event.detail && event.detail.target ? event.detail.target : document);
    });
  });
})();
