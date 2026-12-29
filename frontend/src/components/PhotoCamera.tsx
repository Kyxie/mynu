import { useEffect, useRef, useState } from 'react'
import { ImagePlus, LoaderCircle, RefreshCw, Zap, ZapOff } from 'lucide-react'
import { DrawerTitle } from './ui/drawer'
import { messages, type Locale } from '@/lib/locale'
import { capturePhoto } from '@/lib/menu'

type Facing = 'environment' | 'user'
type Preview = { track: MediaStreamTrack; facing: Facing; torchSupported: boolean }
type CameraError = 'cameraUnavailable' | 'cameraSwitchFailed' | 'captureFailed' | 'torchFailed'

export function PhotoCamera({
  locale,
  onCapture,
  importPhotos,
}: {
  locale: Locale
  onCapture: (blob: Blob) => void
  importPhotos: () => void
}) {
  const t = messages[locale]
  const video = useRef<HTMLVideoElement>(null)
  const lastFacing = useRef<Facing>('environment')
  const [cameraRequest, setCameraRequest] = useState<{ facing: Facing }>()
  const [preview, setPreview] = useState<Preview>()
  const [error, setError] = useState<CameraError>()
  const [taking, setTaking] = useState(false)
  const [torch, setTorch] = useState(false)
  const [changingTorch, setChangingTorch] = useState(false)

  useEffect(() => {
    const element = video.current!
    let stream: MediaStream | undefined
    let requestId = 0
    let starting = false
    let facing = cameraRequest?.facing

    function stop() {
      requestId++
      starting = false
      stream?.getTracks().forEach((track) => track.stop())
      stream = undefined
      element.srcObject = null
    }

    function getStream(facingMode: ConstrainDOMString) {
      return navigator.mediaDevices.getUserMedia({
        audio: false,
        video: { facingMode, width: { ideal: 1920 }, height: { ideal: 1920 } },
      })
    }

    async function start() {
      if (starting || stream) return
      starting = true
      const id = ++requestId
      try {
        let next: MediaStream
        let switchFailed = false
        try {
          next = await getStream(facing ? { exact: facing } : { ideal: lastFacing.current })
        } catch (cause) {
          if (id !== requestId) return
          if (!facing || facing === lastFacing.current) throw cause
          facing = undefined
          switchFailed = true
          next = await getStream({ ideal: lastFacing.current })
        }
        if (id !== requestId) {
          next.getTracks().forEach((track) => track.stop())
          return
        }

        stream = next
        const [track] = stream.getVideoTracks()
        if (!track || track.readyState === 'ended') throw new Error('Camera track unavailable')
        const settings = track.getSettings()
        const activeFacing =
          settings.facingMode === 'user' || settings.facingMode === 'environment'
            ? settings.facingMode
            : (facing ?? lastFacing.current)
        const capabilities = track.getCapabilities?.() as
          (MediaTrackCapabilities & { torch?: boolean }) | undefined
        track.addEventListener(
          'ended',
          () => {
            if (id !== requestId) return
            pause()
            setError('cameraUnavailable')
          },
          { once: true },
        )
        element.srcObject = stream
        await element.play()
        if (id !== requestId) return
        lastFacing.current = activeFacing
        setPreview({ track, facing: activeFacing, torchSupported: capabilities?.torch === true })
        setError(
          switchFailed || (facing && facing !== activeFacing) ? 'cameraSwitchFailed' : undefined,
        )
      } catch {
        if (id !== requestId) return
        pause()
        setError('cameraUnavailable')
      } finally {
        if (id === requestId) starting = false
      }
    }

    function pause() {
      stop()
      setPreview(undefined)
      setError(undefined)
      setTorch(false)
    }

    function visibilityChanged() {
      if (document.hidden) pause()
      else void start()
    }

    function restore(event: PageTransitionEvent) {
      if (event.persisted && !document.hidden) void start()
    }

    if (!document.hidden) void start()
    document.addEventListener('visibilitychange', visibilityChanged)
    window.addEventListener('pagehide', pause)
    window.addEventListener('pageshow', restore)
    return () => {
      stop()
      document.removeEventListener('visibilitychange', visibilityChanged)
      window.removeEventListener('pagehide', pause)
      window.removeEventListener('pageshow', restore)
    }
  }, [cameraRequest])

  function switchCamera() {
    if (!preview || taking) return
    const next = preview.facing === 'user' ? 'environment' : 'user'
    setPreview(undefined)
    setError(undefined)
    setTorch(false)
    setCameraRequest({ facing: next })
  }

  async function toggleTorch() {
    const track = preview?.track
    if (!preview?.torchSupported || !track || changingTorch) return
    setChangingTorch(true)
    setError(undefined)
    try {
      const constraint: MediaTrackConstraintSet & { torch: boolean } = { torch: !torch }
      await track.applyConstraints({ ...track.getConstraints(), advanced: [constraint] })
      if (track.readyState === 'live') setTorch(!torch)
    } catch {
      if (track.readyState === 'live') setError('torchFailed')
    } finally {
      setChangingTorch(false)
    }
  }

  async function takePhoto() {
    const element = video.current
    if (!element || !preview || taking || preview.track.readyState !== 'live') return
    setTaking(true)
    setError(undefined)
    try {
      const blob = await capturePhoto(element, preview.facing === 'user')
      if (video.current === element && preview.track.readyState === 'live') onCapture(blob)
    } catch {
      if (video.current === element && preview.track.readyState === 'live')
        setError('captureFailed')
    } finally {
      setTaking(false)
    }
  }

  const unavailable = error === 'cameraUnavailable'
  return (
    <div className="camera-layout">
      <DrawerTitle className="sr-only">{t.camera}</DrawerTitle>
      <div className="camera-preview">
        <video
          ref={video}
          autoPlay
          muted
          playsInline
          aria-hidden="true"
          data-mirrored={preview?.facing === 'user' || undefined}
        />
        {unavailable ? (
          <div className="camera-fallback">
            <p role="alert">{t.cameraUnavailable}</p>
            <button
              type="button"
              className="camera-control"
              aria-label={t.importPhotos}
              onClick={importPhotos}
            >
              <ImagePlus size={21} aria-hidden />
            </button>
          </div>
        ) : !preview ? (
          <div className="camera-fallback" role="status" aria-label={t.startingCamera}>
            <LoaderCircle size={24} className="motion-safe:animate-spin" aria-hidden />
          </div>
        ) : (
          error && (
            <p className="camera-notice" role="alert">
              {t[error]}
            </p>
          )
        )}
      </div>
      <div className="camera-controls">
        <button
          type="button"
          className="camera-control"
          aria-label={t.cameraTorch}
          aria-pressed={torch}
          disabled={!preview?.torchSupported || changingTorch}
          onClick={() => void toggleTorch()}
        >
          {torch ? <Zap size={21} aria-hidden /> : <ZapOff size={21} aria-hidden />}
        </button>
        <button
          type="button"
          className="camera-shutter"
          aria-label={t.takePhoto}
          disabled={!preview || taking}
          onClick={() => void takePhoto()}
        />
        <button
          type="button"
          className="camera-control"
          aria-label={t.switchCamera}
          disabled={!preview || taking}
          onClick={switchCamera}
        >
          <RefreshCw size={21} aria-hidden />
        </button>
      </div>
    </div>
  )
}
