export function parseCoordinate(value) {
  if (value === null || value === undefined || value === '') {
    return null
  }
  const num = typeof value === 'number' ? value : parseFloat(value)
  if (isNaN(num) || !isFinite(num)) {
    return null
  }
  return num
}

export function isValidCoordinate(lat, lng) {
  const latitude = parseCoordinate(lat)
  const longitude = parseCoordinate(lng)
  if (latitude === null || longitude === null) {
    return false
  }
  return latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180
}

export function formatLatitude(value) {
  const num = parseCoordinate(value)
  if (num === null) return '未知'
  const suffix = num >= 0 ? '°N' : '°S'
  return `${Math.abs(num).toFixed(6)}${suffix}`
}

export function formatLongitude(value) {
  const num = parseCoordinate(value)
  if (num === null) return '未知'
  const suffix = num >= 0 ? '°E' : '°W'
  return `${Math.abs(num).toFixed(6)}${suffix}`
}

export function formatCoordinate(value, type) {
  if (type === 'lat') {
    return formatLatitude(value)
  }
  return formatLongitude(value)
}

export function formatShortLatitude(value) {
  const num = parseCoordinate(value)
  if (num === null) return '-'
  return `${num.toFixed(4)}°N`
}

export function formatShortLongitude(value) {
  const num = parseCoordinate(value)
  if (num === null) return '-'
  return `${num.toFixed(4)}°E`
}

export function getSafeCoordinates(record) {
  if (!record) return null
  
  const lat = parseCoordinate(record.latitude)
  const lng = parseCoordinate(record.longitude)
  
  if (!isValidCoordinate(lat, lng)) {
    return null
  }
  
  return { lat, lng }
}

export function filterValidCoordinates(records) {
  if (!Array.isArray(records)) return []
  return records.filter(r => isValidCoordinate(r.latitude, r.longitude))
}
