// Zero-dependency ISO BMFF (H.264 / avc1) MP4 muxer + WebCodecs hardware-accelerated GIF->MP4 exporter.
// Produces faststart (moov-before-mdat) standards-compliant MP4 files with accurate variable frame timing,
// full support for GIF trim, speed, and per-frame segmented hand-drawn annotations.
(function (global) {
  'use strict';

  function u32(v) {
    const b = new Uint8Array(4);
    new DataView(b.buffer).setUint32(0, v >>> 0, false);
    return b;
  }

  function u16(v) {
    const b = new Uint8Array(2);
    new DataView(b.buffer).setUint16(0, v & 0xffff, false);
    return b;
  }

  function str4(s) {
    return new Uint8Array([s.charCodeAt(0), s.charCodeAt(1), s.charCodeAt(2), s.charCodeAt(3)]);
  }

  function concat(...arrays) {
    let total = 0;
    for (const a of arrays) total += a.byteLength;
    const out = new Uint8Array(total);
    let off = 0;
    for (const a of arrays) {
      out.set(a instanceof Uint8Array ? a : new Uint8Array(a), off);
      off += a.byteLength;
    }
    return out;
  }

  function box(type, ...parts) {
    const body = concat(...parts);
    return concat(u32(8 + body.byteLength), str4(type), body);
  }

  function fullBox(type, version, flags, ...parts) {
    const vf = ((version & 0xff) << 24) | (flags & 0xffffff);
    return box(type, u32(vf), ...parts);
  }

  function buildMP4({ width, height, avcC, samples }) {
    const timescale = 1000;
    let totalDur = 0;
    for (const s of samples) totalDur += s.durationMs;
    if (totalDur <= 0) totalDur = 100;

    const identityMatrix = concat(
      u32(0x00010000), u32(0), u32(0),
      u32(0), u32(0x00010000), u32(0),
      u32(0), u32(0), u32(0x40000000),
    );

    const ftyp = box('ftyp', str4('isom'), u32(512), str4('isom'), str4('iso2'), str4('avc1'), str4('mp41'));

    const mvhd = fullBox('mvhd', 0, 0,
      u32(0), u32(0), u32(timescale), u32(totalDur),
      u32(0x00010000), u16(0x0100), new Uint8Array(10),
      identityMatrix,
      new Uint8Array(24),
      u32(2), // next_track_ID
    );

    const tkhd = fullBox('tkhd', 0, 3,
      u32(0), u32(0), u32(1), u32(0), u32(totalDur),
      new Uint8Array(8),
      u16(0), u16(0), u16(0), u16(0),
      identityMatrix,
      u32((width & 0xffff) << 16),
      u32((height & 0xffff) << 16),
    );

    const mdhd = fullBox('mdhd', 0, 0,
      u32(0), u32(0), u32(timescale), u32(totalDur),
      u16(0x55c4), u16(0),
    );

    const hdlrName = new TextEncoder().encode('VideoHandler\0');
    const hdlr = fullBox('hdlr', 0, 0,
      u32(0), str4('vide'), new Uint8Array(12), hdlrName,
    );

    const vmhd = fullBox('vmhd', 0, 1, new Uint8Array(8));
    const urlBox = fullBox('url ', 0, 1);
    const dref = fullBox('dref', 0, 0, u32(1), urlBox);
    const dinf = box('dinf', dref);

    const avcCBox = box('avcC', avcC);
    const paspBox = box('pasp', u32(1), u32(1));
    const avc1 = box('avc1',
      new Uint8Array(6), u16(1),
      new Uint8Array(16),
      u16(width), u16(height),
      u32(0x00480000), u32(0x00480000),
      u32(0), u16(1),
      new Uint8Array(32),
      u16(0x0018), u16(0xffff),
      avcCBox,
      paspBox,
    );
    const stsd = fullBox('stsd', 0, 0, u32(1), avc1);

    // Run-length encode stts (sample_count, sample_delta)
    const sttsRuns = [];
    for (const s of samples) {
      const d = Math.max(10, Math.round(s.durationMs));
      if (sttsRuns.length > 0 && sttsRuns[sttsRuns.length - 1].delta === d) {
        sttsRuns[sttsRuns.length - 1].count++;
      } else {
        sttsRuns.push({ count: 1, delta: d });
      }
    }
    const sttsParts = [u32(sttsRuns.length)];
    for (const r of sttsRuns) {
      sttsParts.push(u32(r.count), u32(r.delta));
    }
    const stts = fullBox('stts', 0, 0, ...sttsParts);

    const keyIndices = [];
    for (let i = 0; i < samples.length; i++) {
      if (samples[i].isKey) keyIndices.push(i + 1);
    }
    const stssParts = [u32(keyIndices.length)];
    for (const ki of keyIndices) stssParts.push(u32(ki));
    const stss = fullBox('stss', 0, 0, ...stssParts);

    const stsc = fullBox('stsc', 0, 0, u32(1), u32(1), u32(samples.length), u32(1));

    const stszParts = [u32(0), u32(samples.length)];
    for (const s of samples) stszParts.push(u32(s.data.byteLength));
    const stsz = fullBox('stsz', 0, 0, ...stszParts);

    const makeMoov = (chunkOffset) => {
      const stco = fullBox('stco', 0, 0, u32(1), u32(chunkOffset));
      const stbl = box('stbl', stsd, stts, stss, stsc, stsz, stco);
      const minf = box('minf', vmhd, dinf, stbl);
      const mdia = box('mdia', mdhd, hdlr, minf);
      const trak = box('trak', tkhd, mdia);
      return box('moov', mvhd, trak);
    };

    // Two-pass moov offset computation so moov precedes mdat (faststart!)
    const moovMeasure = makeMoov(0);
    const mdatDataOffset = ftyp.byteLength + moovMeasure.byteLength + 8;
    const moov = makeMoov(mdatDataOffset);

    let mdatPayloadLen = 0;
    for (const s of samples) mdatPayloadLen += s.data.byteLength;
    const mdatHeader = concat(u32(8 + mdatPayloadLen), str4('mdat'));

    const chunks = [ftyp, moov, mdatHeader];
    for (const s of samples) chunks.push(s.data);
    return concat(...chunks);
  }

  function uint8ToBase64(bytes) {
    let bin = '';
    const chunk = 0x8000;
    for (let i = 0; i < bytes.length; i += chunk) {
      bin += String.fromCharCode.apply(null, bytes.subarray(i, i + chunk));
    }
    return btoa(bin);
  }

  async function pickSupportedH264Config(width, height, bitrate, framerate) {
    if (typeof global.VideoEncoder === 'undefined' || typeof global.VideoFrame === 'undefined') {
      return null;
    }
    // AVC profiles: Baseline 3.1/4.0, Main 3.1/4.0, High 4.0/4.2
    const codecs = ['avc1.42E01F', 'avc1.42001F', 'avc1.4D001F', 'avc1.640028', 'avc1.640032'];
    for (const codec of codecs) {
      const cfg = {
        codec,
        width,
        height,
        bitrate,
        framerate,
        avc: { format: 'avc' },
      };
      try {
        const sup = await global.VideoEncoder.isConfigSupported(cfg);
        if (sup && sup.supported) return cfg;
      } catch {}
    }
    return null;
  }

  /**
   * Decodes a GIF from assetUrl via native ImageDecoder, renders trimmed/speed-adjusted frames
   * with HandrawRenderer segmented annotations, encodes via native WebCodecs H.264, and muxes into MP4.
   * Returns base64 string (without data URL prefix), or null if WebCodecs H.264 is unsupported.
   */
  async function encodeGIFDocumentToMP4Base64(assetUrl, doc) {
    if (typeof global.ImageDecoder === 'undefined' || typeof global.VideoEncoder === 'undefined') {
      return null;
    }
    const R = global.HandrawRenderer;
    if (!R) return null;

    const layout = R.getFrameLayout(doc);
    // H.264 yuv420p requires even width and even height
    const outW = Math.max(2, Math.ceil(layout.totalW / 2) * 2);
    const outH = Math.max(2, Math.ceil(layout.totalH / 2) * 2);
    const bitrate = Math.max(1200000, Math.min(8000000, Math.round(outW * outH * 4)));

    const cfg = await pickSupportedH264Config(outW, outH, bitrate, 20);
    if (!cfg) return null;

    const resp = await fetch(assetUrl);
    if (!resp.ok) throw new Error('HTTP ' + resp.status);
    const buf = await resp.arrayBuffer();

    const decoder = new global.ImageDecoder({ data: buf, type: 'image/gif' });
    await decoder.tracks.ready;
    const track = decoder.tracks.selectedTrack;
    const totalFrames = Math.max(1, (track && track.frameCount) || 1);

    const ed = (doc && doc.gifEdit) || {};
    const trimStart = Math.max(0, Math.min(totalFrames - 1, ed.trimStart || 0));
    const trimEnd = (ed.trimEnd && ed.trimEnd > 0)
      ? Math.max(trimStart, Math.min(totalFrames - 1, ed.trimEnd))
      : (totalFrames - 1);
    const speed = Math.max(0.25, Math.min(4, ed.speed || 1));

    const encodedChunks = [];
    let avcC = null;
    let encError = null;

    const encoder = new global.VideoEncoder({
      output: (chunk, metadata) => {
        if (!avcC && metadata && metadata.decoderConfig && metadata.decoderConfig.description) {
          const desc = metadata.decoderConfig.description;
          avcC = desc instanceof Uint8Array ? new Uint8Array(desc) : new Uint8Array(desc.buffer || desc);
        }
        const data = new Uint8Array(chunk.byteLength);
        chunk.copyTo(data);
        encodedChunks.push({
          data,
          isKey: chunk.type === 'key',
          timestampUs: chunk.timestamp,
          durationUs: chunk.duration || 0,
        });
      },
      error: (err) => {
        encError = err;
      },
    });
    encoder.configure(cfg);

    const renderCanvas = document.createElement('canvas');
    const encodeCanvas = document.createElement('canvas');
    encodeCanvas.width = outW;
    encodeCanvas.height = outH;
    const encodeCtx = encodeCanvas.getContext('2d');
    const frameBufCanvas = document.createElement('canvas');
    const frameBufCtx = frameBufCanvas.getContext('2d');

    const plannedDurationsMs = [];
    let timestampUs = 0;

    try {
      for (let i = trimStart; i <= trimEnd; i++) {
        if (encError) throw encError;
        const decRes = await decoder.decode({ frameIndex: i, completeFramesOnly: true });
        const vf = decRes.image;
        const rawMs = (typeof vf.duration === 'number' && vf.duration > 0) ? Math.round(vf.duration / 1000) : 100;
        const durMs = Math.max(20, Math.round(rawMs / speed));
        const durUs = durMs * 1000;

        const fw = vf.displayWidth || vf.codedWidth || 1;
        const fh = vf.displayHeight || vf.codedHeight || 1;
        if (frameBufCanvas.width !== fw || frameBufCanvas.height !== fh) {
          frameBufCanvas.width = fw;
          frameBufCanvas.height = fh;
          frameBufCanvas.naturalWidth = fw;
          frameBufCanvas.naturalHeight = fh;
        }
        frameBufCtx.clearRect(0, 0, fw, fh);
        frameBufCtx.drawImage(vf, 0, 0, fw, fh);
        vf.close();

        R.renderDocument(renderCanvas, frameBufCanvas, doc, 1, { frameIndex: i });
        encodeCtx.fillStyle = '#FFFDF9';
        encodeCtx.fillRect(0, 0, outW, outH);
        encodeCtx.drawImage(renderCanvas, 0, 0);

        const frameIdxOut = i - trimStart;
        const outVF = new global.VideoFrame(encodeCanvas, { timestamp: timestampUs, duration: durUs });
        encoder.encode(outVF, { keyFrame: frameIdxOut === 0 || frameIdxOut % 30 === 0 });
        outVF.close();

        plannedDurationsMs.push(durMs);
        timestampUs += durUs;
      }

      await encoder.flush();
      if (encError) throw encError;
    } finally {
      try { encoder.close(); } catch {}
      try { decoder.close(); } catch {}
    }

    if (!avcC || encodedChunks.length === 0) {
      return null;
    }

    const samples = encodedChunks.map((ch, idx) => ({
      data: ch.data,
      isKey: ch.isKey,
      durationMs: plannedDurationsMs[idx] || Math.max(20, Math.round((ch.durationUs || 100000) / 1000)),
    }));

    const mp4Bytes = buildMP4({ width: outW, height: outH, avcC, samples });
    return uint8ToBase64(mp4Bytes);
  }

  global.HandrawMP4 = {
    buildMP4,
    encodeGIFDocumentToMP4Base64,
  };
})(window);
