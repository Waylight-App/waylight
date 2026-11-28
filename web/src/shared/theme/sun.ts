const RAD = Math.PI / 180;
const MS_PER_DAY = 86_400_000;
const UNIX_EPOCH_JULIAN_DAY = 2_440_587.5;
const J2000 = 2_451_545;
/** The sun counts as risen when its centre is this far below the horizon (refraction and disc radius). */
const SUNRISE_ELEVATION = -0.833;

/**
 * Elevation of the sun above the horizon in degrees at a place and moment,
 * from the low-precision solar position formulas of the NOAA calculator
 * (accurate to a fraction of a degree, enough to tell day from night).
 * Computing it needs no network, and polar day and night come out right.
 */
export function sunElevation(at: Date, lat: number, lon: number): number {
  const days = at.getTime() / MS_PER_DAY + UNIX_EPOCH_JULIAN_DAY - J2000;
  const meanLongitude = (280.46 + 0.9856474 * days) % 360;
  const meanAnomaly = (357.528 + 0.9856003 * days) * RAD;
  const eclipticLongitude =
    (meanLongitude + 1.915 * Math.sin(meanAnomaly) + 0.02 * Math.sin(2 * meanAnomaly)) * RAD;
  const obliquity = (23.439 - 0.0000004 * days) * RAD;
  const declination = Math.asin(Math.sin(obliquity) * Math.sin(eclipticLongitude));
  const rightAscension = Math.atan2(
    Math.cos(obliquity) * Math.sin(eclipticLongitude),
    Math.cos(eclipticLongitude),
  );
  const gmstHours = (18.697374558 + 24.06570982441908 * days) % 24;
  const hourAngle = (gmstHours * 15 + lon) * RAD - rightAscension;
  const sine =
    Math.sin(lat * RAD) * Math.sin(declination) +
    Math.cos(lat * RAD) * Math.cos(declination) * Math.cos(hourAngle);
  return Math.asin(sine) / RAD;
}

/** Whether the sun is up at a place at the given moment. */
export function isDaylight(at: Date, lat: number, lon: number): boolean {
  return sunElevation(at, lat, lon) > SUNRISE_ELEVATION;
}
