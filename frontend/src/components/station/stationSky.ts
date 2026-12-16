// SEERCAT-CUSTOM(ui-theme): drifting dust, shooting stars and a passing ship behind the home hero.
interface Dust { x: number; y: number; z: number; phase: number }
interface Meteor { x: number; y: number; speed: number; life: number }

export function createSky(canvas: HTMLCanvasElement) {
  const ctx = canvas.getContext('2d')
  let dust: Dust[] = []
  let meteors: Meteor[] = []
  let ship: { x: number; y: number } | null = null

  function resize() {
    canvas.width = canvas.offsetWidth
    canvas.height = canvas.offsetHeight
    dust = Array.from({ length: Math.round(canvas.width / 17) }, () => ({
      x: Math.random() * canvas.width,
      y: Math.random() * canvas.height,
      z: Math.random(),
      phase: Math.random() * 7
    }))
  }

  function draw(time: number) {
    if (!ctx) return
    const { width, height } = canvas
    ctx.clearRect(0, 0, width, height)

    for (const speck of dust) {
      speck.y -= 0.08 + speck.z * 0.28
      speck.x += Math.sin(time / 2600 + speck.phase) * 0.16
      if (speck.y < -5) {
        speck.y = height + 5
        speck.x = Math.random() * width
      }
      ctx.globalAlpha = (0.2 + 0.5 * Math.abs(Math.sin(time / 1100 + speck.phase))) * (0.4 + speck.z * 0.6)
      ctx.fillStyle = speck.z > 0.45 ? '#ffb56b' : '#cfdcff'
      ctx.beginPath()
      ctx.arc(speck.x, speck.y, 0.6 + speck.z * 1.7, 0, 7)
      ctx.fill()
    }

    for (const meteor of meteors) {
      meteor.x += meteor.speed
      meteor.y += meteor.speed * 0.42
      meteor.life -= 0.016
      ctx.globalAlpha = Math.max(0, meteor.life)
      const trail = ctx.createLinearGradient(meteor.x, meteor.y, meteor.x - 140, meteor.y - 59)
      trail.addColorStop(0, '#fff')
      trail.addColorStop(1, '#ffb56b00')
      ctx.strokeStyle = trail
      ctx.lineWidth = 2
      ctx.beginPath()
      ctx.moveTo(meteor.x, meteor.y)
      ctx.lineTo(meteor.x - 140, meteor.y - 59)
      ctx.stroke()
    }
    meteors = meteors.filter((meteor) => meteor.life > 0)
    if (Math.random() < 0.004) {
      meteors.push({ x: Math.random() * width * 0.5, y: Math.random() * height * 0.3, speed: 9 + Math.random() * 4, life: 1 })
    }

    if (!ship && Math.random() < 0.002) ship = { x: -40, y: height * (0.6 + Math.random() * 0.2) }
    if (ship) {
      ship.x += 1.1
      const y = ship.y + Math.sin(ship.x / 60) * 5
      const alpha = Math.min(1, (width * 0.36 - ship.x) / 120)
      if (alpha <= 0) {
        ship = null
      } else {
        ctx.globalAlpha = alpha
        const flame = ctx.createLinearGradient(ship.x - 50, 0, ship.x, 0)
        flame.addColorStop(0, '#ff7a0000')
        flame.addColorStop(1, '#ff9a3d')
        ctx.fillStyle = flame
        ctx.fillRect(ship.x - 50, y - 1.5, 50, 3)
        ctx.fillStyle = '#f9eee4'
        ctx.beginPath()
        ctx.ellipse(ship.x + 7, y, 11, 5, 0, 0, 7)
        ctx.fill()
        ctx.fillStyle = '#212025'
        ctx.beginPath()
        ctx.ellipse(ship.x + 11, y - 1, 4, 2.4, 0, 0, 7)
        ctx.fill()
      }
    }
    ctx.globalAlpha = 1
  }

  return { resize, draw }
}
