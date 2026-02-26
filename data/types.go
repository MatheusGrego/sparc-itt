package data

// RadialBin holds one radial measurement from SPARC.
type RadialBin struct {
	Radius float64 // kpc
	Vobs   float64 // km/s observed rotation
	ErrV   float64 // uncertainty on Vobs
	Vgas   float64 // gas contribution (km/s)
	Vdisk  float64 // stellar disk contribution (km/s)
	Vbulge float64 // stellar bulge contribution (km/s)
	SBdisk float64 // disk surface brightness
}

// Galaxy holds parsed SPARC data for one galaxy.
type Galaxy struct {
	Name        string
	Bins        []RadialBin
	Quality     int     // 1=high, 2=medium, 3=low
	Distance    float64 // Mpc
	Inclination float64 // degrees
	Luminosity  float64 // L☉ at 3.6μm
	HubbleType  int
}
