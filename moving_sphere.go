package main

type moving_sphere struct {
	center0, center1 Vec3
	time0, time1     float64
	radius           float64
	mat              material
}

func (s moving_sphere) center(time float64) Vec3 {
	return vec_add(s.center0, vec_mul_scalar(vec_sub(s.center1, s.center0), (time-s.time0)/(s.time1-s.time0)))
}

func (s moving_sphere) hit(r ray, t_min float64, t_max float64, rec *hit_record) bool {
	return sphere{s.center(r.time), s.radius, s.mat}.hit(r, t_min, t_max, rec)
}

func (s moving_sphere) bounding_box(time0, time1 float64) (aabb, bool) {
	box0, _ := sphere{s.center(time0), s.radius, s.mat}.bounding_box(time0, time1)
	box1, _ := sphere{s.center(time1), s.radius, s.mat}.bounding_box(time0, time1)
	return surrounding_box(box0, box1), true
}
