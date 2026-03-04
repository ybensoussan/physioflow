package db

const schema = `
CREATE TABLE IF NOT EXISTS pathologies (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT    NOT NULL UNIQUE,
    description TEXT    NOT NULL DEFAULT '',
    body_region TEXT    NOT NULL DEFAULT 'general',
    sort_order  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS exercises (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT    NOT NULL UNIQUE,
    description  TEXT    NOT NULL DEFAULT '',
    image_url    TEXT    NOT NULL DEFAULT '',
    sets         INTEGER NOT NULL DEFAULT 3,
    reps         INTEGER NOT NULL DEFAULT 10,
    duration_sec INTEGER NOT NULL DEFAULT 0,
    rest_sec     INTEGER NOT NULL DEFAULT 30,
    difficulty   TEXT    NOT NULL DEFAULT 'medium',
    phase        TEXT    NOT NULL DEFAULT 'functional',
    notes        TEXT    NOT NULL DEFAULT '',
    favorited    INTEGER NOT NULL DEFAULT 0,
    sort_order   INTEGER NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS instructions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    exercise_id INTEGER NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    step_number INTEGER NOT NULL,
    text        TEXT    NOT NULL,
    UNIQUE (exercise_id, step_number)
);

CREATE TABLE IF NOT EXISTS exercise_pathologies (
    exercise_id  INTEGER NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    pathology_id INTEGER NOT NULL REFERENCES pathologies(id) ON DELETE CASCADE,
    PRIMARY KEY (exercise_id, pathology_id)
);

CREATE TABLE IF NOT EXISTS plans (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT    NOT NULL,
    description  TEXT    NOT NULL DEFAULT '',
    patient_name TEXT    NOT NULL DEFAULT '',
    sort_order   INTEGER NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS plan_exercises (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    plan_id              INTEGER NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    exercise_id          INTEGER NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    sort_order           INTEGER NOT NULL DEFAULT 0,
    times_per_day        INTEGER NOT NULL DEFAULT 1,
    sets_override        INTEGER,
    reps_override        INTEGER,
    duration_sec_override INTEGER,
    rest_sec_override    INTEGER,
    notes_override       TEXT
);

CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL DEFAULT ''
);

-- Seed common pathologies
INSERT OR IGNORE INTO pathologies (name, description, body_region, sort_order) VALUES
    ('ACL Reconstruction', 'Post-surgical rehabilitation following anterior cruciate ligament repair', 'knee', 1),
    ('Patellofemoral Syndrome', 'Knee pain around the kneecap from overuse or structural issues', 'knee', 2),
    ('Meniscus Tear', 'Rehabilitation following meniscal injury or repair', 'knee', 3),
    ('Rotator Cuff', 'Strengthening and mobilization for rotator cuff injuries and repairs', 'shoulder', 4),
    ('Shoulder Impingement', 'Exercises to reduce subacromial compression and restore function', 'shoulder', 5),
    ('Frozen Shoulder', 'Gradual mobility restoration for adhesive capsulitis', 'shoulder', 6),
    ('Lower Back Pain', 'Core stabilization and mobility for lumbar dysfunction', 'spine', 7),
    ('Disc Herniation', 'Decompression and stabilization for disc-related radiculopathy', 'spine', 8),
    ('Hip Replacement', 'Post-operative strengthening and gait rehabilitation', 'hip', 9),
    ('IT Band Syndrome', 'Stretching and strengthening for iliotibial band tightness', 'hip', 10),
    ('Ankle Sprain', 'Proprioception and stability exercises following lateral ankle sprain', 'ankle', 11),
    ('Achilles Tendinopathy', 'Eccentric loading and progressive tendon rehabilitation', 'ankle', 12),
    ('Plantar Fasciitis', 'Stretching and intrinsic foot muscle strengthening', 'ankle', 13),
    ('Cervical Strain', 'Gentle mobilization and postural retraining for neck pain', 'neck', 14),
    ('Sciatica', 'Nerve mobilization and core stability for sciatic nerve pain', 'spine', 15);
`

// seedExercises is run only when the exercises table is empty.
const seedExercises = `
-- ── Knee ─────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Quad Sets',
 'An isometric quadriceps contraction performed in a lying position to reduce swelling, prevent atrophy, and reestablish volitional quad control in the early post-operative phase.',
 3, 10, 0, 30, 'easy', 'acute',
 'Hold each contraction for 5–6 seconds. Ensure the knee is fully extended. Can be performed with a rolled towel under the knee for comfort.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie flat on your back with your operated leg straight on the bed or floor.' FROM exercises WHERE title='Quad Sets';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Place a small rolled towel under your knee if needed for comfort.' FROM exercises WHERE title='Quad Sets';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Tighten your thigh muscle by pressing the back of your knee firmly down.' FROM exercises WHERE title='Quad Sets';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold the contraction for 5–6 seconds, then slowly relax.' FROM exercises WHERE title='Quad Sets';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Rest for 2 seconds between each rep.' FROM exercises WHERE title='Quad Sets';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Sets' AND p.name='ACL Reconstruction';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Sets' AND p.name='Patellofemoral Syndrome';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Sets' AND p.name='Meniscus Tear';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Straight Leg Raise',
 'A closed-kinetic-chain-free exercise that strengthens the quadriceps and hip flexors without placing stress on the healing ACL graft or surgical site.',
 3, 15, 0, 45, 'easy', 'subacute',
 'Keep the quad contracted throughout the movement to protect the graft. Avoid if significant quad lag is present.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie on your back, bend the uninvolved knee and place that foot flat on the floor.' FROM exercises WHERE title='Straight Leg Raise';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Tighten the quad on your straight (involved) leg.' FROM exercises WHERE title='Straight Leg Raise';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Lift the straight leg to the height of the opposite knee, keeping the foot flexed.' FROM exercises WHERE title='Straight Leg Raise';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold at the top for 2 seconds, then slowly lower back down.' FROM exercises WHERE title='Straight Leg Raise';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Straight Leg Raise' AND p.name='ACL Reconstruction';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Straight Leg Raise' AND p.name='Hip Replacement';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Terminal Knee Extension',
 'A resistance-band exercise that isolates terminal (last 30°) knee extension to selectively activate the VMO and restore full extension under load.',
 3, 15, 0, 30, 'medium', 'subacute',
 'Anchor band at knee height behind the patient. Common error: allowing the knee to go into hyperextension.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Anchor a resistance band at knee height and loop it behind your knee.' FROM exercises WHERE title='Terminal Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Stand facing the anchor point, feet shoulder-width apart.' FROM exercises WHERE title='Terminal Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Slightly bend the involved knee to ~30°, keeping hips level.' FROM exercises WHERE title='Terminal Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Straighten the knee fully against the band resistance, squeezing the quad at end range.' FROM exercises WHERE title='Terminal Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Slowly return to the starting 30° bend. Do not hyperextend.' FROM exercises WHERE title='Terminal Knee Extension';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Terminal Knee Extension' AND p.name='ACL Reconstruction';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Terminal Knee Extension' AND p.name='Patellofemoral Syndrome';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Single Leg Squat',
 'A functional single-limb squat that challenges quad strength, hip stability, and neuromuscular control. A key exercise for return-to-sport readiness.',
 3, 8, 0, 60, 'hard', 'functional',
 'Watch for valgus collapse of the knee. Patient should be able to complete pain-free before return to sport clearance.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand on the involved leg with arms extended forward for balance.' FROM exercises WHERE title='Single Leg Squat';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Slowly lower into a single leg squat to approximately 60° of knee flexion.' FROM exercises WHERE title='Single Leg Squat';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Keep your knee tracking over your second toe — do not let it collapse inward.' FROM exercises WHERE title='Single Leg Squat';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Maintain an upright trunk and level hips throughout the movement.' FROM exercises WHERE title='Single Leg Squat';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Push through the heel to return to standing.' FROM exercises WHERE title='Single Leg Squat';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Squat' AND p.name='ACL Reconstruction';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Squat' AND p.name='Patellofemoral Syndrome';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Squat' AND p.name='IT Band Syndrome';

-- ── Shoulder ─────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Pendulum Circles',
 'A passive gravity-assisted shoulder mobility exercise that uses trunk momentum to produce gentle glenohumeral distraction and reduce pain and guarding.',
 3, 10, 0, 30, 'easy', 'acute',
 'Patient should lean over a table and let the arm hang freely. Movement comes from the trunk, not the shoulder muscles. Use clockwise and counter-clockwise circles.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lean forward and support yourself with your uninvolved arm on a table or chair.' FROM exercises WHERE title='Pendulum Circles';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Let your affected arm hang freely toward the floor — completely relaxed.' FROM exercises WHERE title='Pendulum Circles';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Use gentle body sway to create small clockwise circular movements with the hanging arm.' FROM exercises WHERE title='Pendulum Circles';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'After 10 circles, reverse direction for 10 counter-clockwise circles.' FROM exercises WHERE title='Pendulum Circles';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Keep the shoulder muscles fully relaxed throughout — movement is passive.' FROM exercises WHERE title='Pendulum Circles';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Pendulum Circles' AND p.name='Rotator Cuff';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Pendulum Circles' AND p.name='Frozen Shoulder';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Side-lying External Rotation',
 'An isolated rotator cuff strengthening exercise targeting the infraspinatus and teres minor in a gravity-minimized position.',
 3, 12, 0, 45, 'medium', 'subacute',
 'Keep elbow at 90° and tucked to the side throughout. Stop at neutral (0°) rotation — avoid excessive external rotation in the acute/subacute phase.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie on your uninvolved side with your affected arm on top, elbow bent to 90°.' FROM exercises WHERE title='Side-lying External Rotation';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Tuck a small towel roll under your elbow to keep it slightly off your side.' FROM exercises WHERE title='Side-lying External Rotation';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Holding a light dumbbell, slowly rotate the arm upward as far as comfortable.' FROM exercises WHERE title='Side-lying External Rotation';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold 2 seconds at the top, then slowly lower back to the starting position.' FROM exercises WHERE title='Side-lying External Rotation';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side-lying External Rotation' AND p.name='Rotator Cuff';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side-lying External Rotation' AND p.name='Shoulder Impingement';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Scapular Wall Slide',
 'A closed-kinetic-chain scapular stabilization exercise that trains upward rotation and serratus anterior activation to improve subacromial space during elevation.',
 3, 10, 0, 30, 'medium', 'subacute',
 'Patient should maintain light contact with the wall throughout. Avoid shrugging — cue "keep shoulders away from ears".');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand with your back against a smooth wall, feet 6 inches from the base.' FROM exercises WHERE title='Scapular Wall Slide';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Place both arms against the wall in a "goalpost" position (90° shoulder, 90° elbow).' FROM exercises WHERE title='Scapular Wall Slide';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Keeping the back of your arms on the wall, slowly slide them up overhead.' FROM exercises WHERE title='Scapular Wall Slide';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Squeeze your shoulder blades down and together as you raise your arms.' FROM exercises WHERE title='Scapular Wall Slide';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Slowly slide back to the starting goalpost position.' FROM exercises WHERE title='Scapular Wall Slide';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Scapular Wall Slide' AND p.name='Shoulder Impingement';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Scapular Wall Slide' AND p.name='Rotator Cuff';

-- ── Spine ─────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Knee to Chest Stretch',
 'A gentle lumbar flexion mobilization that reduces nerve root tension, stretches the lumbar erectors, and provides symptomatic relief in the acute phase of low back pain.',
 3, 10, 30, 20, 'easy', 'acute',
 'Hold each stretch for 20–30 seconds. Perform bilaterally. Avoid if this position reproduces or increases leg symptoms (possible disc involvement).');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie on your back with your knees bent and feet flat on the floor.' FROM exercises WHERE title='Knee to Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Bring one knee up toward your chest and grasp behind the thigh or shin.' FROM exercises WHERE title='Knee to Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Gently pull the knee toward your chest until you feel a comfortable stretch in your lower back.' FROM exercises WHERE title='Knee to Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold for 20–30 seconds, breathing normally. Then switch legs.' FROM exercises WHERE title='Knee to Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Finally, bring both knees to the chest together for a final stretch.' FROM exercises WHERE title='Knee to Chest Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Knee to Chest Stretch' AND p.name='Lower Back Pain';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Knee to Chest Stretch' AND p.name='Sciatica';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Bird Dog',
 'A core stabilization exercise that trains anti-rotation and lumbar multifidus activation through contralateral limb extension in a quadruped position.',
 3, 10, 0, 45, 'medium', 'subacute',
 'Spine should remain neutral (no sagging or arching) throughout. Quality of movement over quantity. Cue: "think of balancing a glass of water on your lower back".');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Start on your hands and knees with wrists under shoulders and knees under hips.' FROM exercises WHERE title='Bird Dog';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Brace your core gently — draw your belly button in slightly.' FROM exercises WHERE title='Bird Dog';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Simultaneously extend your right arm forward and your left leg back.' FROM exercises WHERE title='Bird Dog';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold for 2–3 seconds, keeping your back flat and hips level.' FROM exercises WHERE title='Bird Dog';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Slowly return to the starting position and repeat on the opposite side.' FROM exercises WHERE title='Bird Dog';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Bird Dog' AND p.name='Lower Back Pain';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Bird Dog' AND p.name='Disc Herniation';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Bird Dog' AND p.name='Sciatica';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Dead Bug',
 'A supine core stabilization exercise that challenges lumbar spine stability through controlled contralateral limb extension while maintaining a neutral pelvis.',
 3, 8, 0, 60, 'medium', 'functional',
 'Lower back must remain flat against the floor throughout — no lumbar extension permitted. Start with arm-only or leg-only variations if the full movement is too challenging.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie on your back with your arms pointing toward the ceiling and knees bent at 90° in the air (tabletop position).' FROM exercises WHERE title='Dead Bug';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Press your lower back firmly into the floor and maintain this contact throughout.' FROM exercises WHERE title='Dead Bug';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Slowly extend your right arm overhead and your left leg out straight, hovering just above the floor.' FROM exercises WHERE title='Dead Bug';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold for 2 seconds, then return to the start position.' FROM exercises WHERE title='Dead Bug';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Repeat on the opposite side. If your lower back lifts, reduce your range of motion.' FROM exercises WHERE title='Dead Bug';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Dead Bug' AND p.name='Lower Back Pain';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Dead Bug' AND p.name='Disc Herniation';

-- ── Ankle / Foot ──────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Plantar Fascia Stretch',
 'A self-stretch of the plantar fascia and intrinsic foot muscles, most effective when performed immediately on waking before the first steps of the day.',
 3, 10, 30, 20, 'easy', 'acute',
 'Most beneficial done first thing in the morning before weight-bearing. Hold each stretch for 20–30 seconds.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit on the edge of a chair or in bed before standing.' FROM exercises WHERE title='Plantar Fascia Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Cross your affected foot over the opposite knee.' FROM exercises WHERE title='Plantar Fascia Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Grasp the toes of the affected foot and pull them gently back toward your shin.' FROM exercises WHERE title='Plantar Fascia Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'You should feel a stretch along the arch and bottom of your foot.' FROM exercises WHERE title='Plantar Fascia Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Hold for 30 seconds, relax, and repeat.' FROM exercises WHERE title='Plantar Fascia Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Plantar Fascia Stretch' AND p.name='Plantar Fasciitis';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Eccentric Heel Drop',
 'The gold-standard tendon loading exercise for Achilles tendinopathy. Eccentric loading promotes tendon collagen remodeling and increases mechanical tolerance.',
 3, 15, 0, 60, 'medium', 'subacute',
 'Use both legs to rise, then lower slowly on the involved leg only. Expect some discomfort during the exercise (5/10 max) — this is normal. Pain should not linger >24h post-exercise.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand on the edge of a step with the balls of both feet on the step, heels hanging off.' FROM exercises WHERE title='Eccentric Heel Drop';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Rise up on both feet to the top position (calf raised).' FROM exercises WHERE title='Eccentric Heel Drop';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Shift your weight to the involved foot only.' FROM exercises WHERE title='Eccentric Heel Drop';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Slowly lower your heel below the step level over 3–4 seconds.' FROM exercises WHERE title='Eccentric Heel Drop';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Use both feet to rise back up, then repeat.' FROM exercises WHERE title='Eccentric Heel Drop';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Eccentric Heel Drop' AND p.name='Achilles Tendinopathy';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Eccentric Heel Drop' AND p.name='Plantar Fasciitis';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Single Leg Balance',
 'A foundational proprioception exercise that retrains ankle mechanoreceptors and restores neuromuscular stability following lateral ankle sprain.',
 3, 1, 30, 30, 'medium', 'functional',
 'Progress through surfaces: firm floor → foam pad → BOSU. Add perturbation challenges (catching a ball) once 30 seconds on stable surface is achieved.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand near a wall or chair for safety in case of loss of balance.' FROM exercises WHERE title='Single Leg Balance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Shift your weight onto the involved ankle and lift the other foot slightly off the floor.' FROM exercises WHERE title='Single Leg Balance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Balance for 30 seconds, keeping your ankle stable and gaze fixed on a point ahead.' FROM exercises WHERE title='Single Leg Balance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'If 30 seconds is easy, progress to a foam pad or add a small perturbation challenge.' FROM exercises WHERE title='Single Leg Balance';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Balance' AND p.name='Ankle Sprain';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Balance' AND p.name='ACL Reconstruction';

-- ── Neck ─────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Chin Tucks',
 'A cervical retraction exercise that strengthens the deep cervical flexors and corrects forward head posture, the primary driver of cervicogenic headache and upper neck pain.',
 3, 10, 5, 20, 'easy', 'acute',
 'Movement is a pure retraction (glide back), NOT a flexion (chin down). Cue: "make a double chin". Can be performed seated or supine.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit upright or lie on your back. Relax your jaw and shoulders.' FROM exercises WHERE title='Chin Tucks';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Keeping your eyes level, gently draw your chin straight back — as if making a double chin.' FROM exercises WHERE title='Chin Tucks';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Do not tilt your head down — the movement is a horizontal glide backward.' FROM exercises WHERE title='Chin Tucks';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Hold the retracted position for 5 seconds, then slowly return.' FROM exercises WHERE title='Chin Tucks';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'You should feel a gentle stretch at the base of the skull. Stop if symptoms radiate.' FROM exercises WHERE title='Chin Tucks';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Chin Tucks' AND p.name='Cervical Strain';
`

// seedGeriatric adds pathologies and exercises tailored for the geriatric population.
// Uses INSERT OR IGNORE so it is fully idempotent and safe to run on existing databases.
const seedGeriatric = `
-- ── Geriatric pathologies ─────────────────────────────────────────────────────
INSERT OR IGNORE INTO pathologies (name, description, body_region, sort_order) VALUES
    ('Osteoporosis',              'Bone density loss requiring low-impact loading and fall prevention strategies', 'general', 16),
    ('Hip Fracture',              'Post-operative rehabilitation following hip fracture and surgical fixation', 'hip', 17),
    ('Knee Osteoarthritis',       'Degenerative joint disease of the knee requiring pain-free strengthening', 'knee', 18),
    ('Falls Prevention',          'Balance and strength training to reduce fall risk in older adults', 'general', 19),
    ('General Deconditioning',    'Whole-body reconditioning for frail or bed-bound elderly patients', 'general', 20),
    ('Parkinson''s Disease',      'Movement and balance rehabilitation for Parkinson''s disease', 'general', 21);

-- ── Geriatric exercises ───────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Sit-to-Stand',
 'The most functionally important exercise for older adults. Trains quadriceps, gluteals, and ankle plantarflexors while directly improving the ability to rise from a chair independently.',
 3, 10, 0, 60, 'easy', 'functional',
 'Use a firm chair without armrests if possible. Start with hands on thighs for support; progress to arms crossed over chest. Count 2 seconds up, pause, 3 seconds down.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit near the front edge of a firm chair with feet flat on the floor, hip-width apart.' FROM exercises WHERE title='Sit-to-Stand';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Lean forward slightly so your nose is over your toes.' FROM exercises WHERE title='Sit-to-Stand';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Push through your heels to rise to a full standing position.' FROM exercises WHERE title='Sit-to-Stand';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Pause briefly at the top, then slowly lower back to the seat over 3 seconds.' FROM exercises WHERE title='Sit-to-Stand';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 5, 'Tap the seat lightly before rising again — do not fully rest between reps.' FROM exercises WHERE title='Sit-to-Stand';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Sit-to-Stand' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Sit-to-Stand' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Sit-to-Stand' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Sit-to-Stand' AND p.name='Hip Fracture';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Heel Raises (Standing)',
 'A calf-strengthening and balance exercise performed at a kitchen counter or chair back. Improves ankle stability and reduces fall risk by training the plantarflexors under load.',
 3, 15, 0, 45, 'easy', 'functional',
 'Use fingertip support only — do not grip the support. Progress from bilateral to single-leg as strength allows. Rise fully to the ball of the foot.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand behind a sturdy chair or at the kitchen counter, lightly resting your fingertips for balance.' FROM exercises WHERE title='Heel Raises (Standing)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'With feet hip-width apart, slowly rise up onto the balls of both feet.' FROM exercises WHERE title='Heel Raises (Standing)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Hold at the top for 1–2 seconds.' FROM exercises WHERE title='Heel Raises (Standing)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Slowly lower your heels back to the floor over 3 seconds.' FROM exercises WHERE title='Heel Raises (Standing)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel Raises (Standing)' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel Raises (Standing)' AND p.name='Osteoporosis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel Raises (Standing)' AND p.name='General Deconditioning';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Seated Marching',
 'A gentle seated cardiovascular and hip flexor exercise suitable for frail or early post-operative patients. Maintains lower limb circulation and hip mobility without weight-bearing stress.',
 3, 20, 0, 30, 'easy', 'acute',
 'Can be performed in any firm chair. Count each leg lift as one rep. Progress by adding light ankle weights (0.5–1 kg) when 20 reps feel easy.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit upright near the front of a firm chair, feet flat on the floor.' FROM exercises WHERE title='Seated Marching';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Lift your right knee as high as comfortable, as if marching in place.' FROM exercises WHERE title='Seated Marching';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Lower the right foot back to the floor, then lift the left knee.' FROM exercises WHERE title='Seated Marching';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Continue alternating legs at a comfortable marching rhythm.' FROM exercises WHERE title='Seated Marching';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Marching' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Marching' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Marching' AND p.name='Parkinson''s Disease';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Wall Push-Ups',
 'A modified upper-body push-up performed against a wall, providing upper extremity strengthening with minimal joint stress — ideal for patients with osteoporosis or limited floor mobility.',
 3, 10, 0, 45, 'easy', 'functional',
 'Feet closer to wall = easier. Feet further from wall = harder. Keep the body in a straight line throughout. Do not allow the lower back to sag.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand an arm''s length from a smooth wall and place both palms flat at shoulder height.' FROM exercises WHERE title='Wall Push-Ups';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Keep your body in a straight line from heels to head.' FROM exercises WHERE title='Wall Push-Ups';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Slowly bend your elbows to lower your chest toward the wall over 3 seconds.' FROM exercises WHERE title='Wall Push-Ups';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Push back to the start position, straightening the arms fully.' FROM exercises WHERE title='Wall Push-Ups';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wall Push-Ups' AND p.name='Osteoporosis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wall Push-Ups' AND p.name='General Deconditioning';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Standing Hip Abduction',
 'A hip abductor strengthening exercise performed standing at a support. Targets the gluteus medius to improve lateral stability, reduce Trendelenburg gait, and lower fall risk.',
 3, 12, 0, 45, 'easy', 'subacute',
 'Keep the standing leg slightly bent. Lift only to hip height — do not hike the pelvis. Progress by adding a light resistance band above the knees.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand sideways next to a chair or counter, holding the support with one hand.' FROM exercises WHERE title='Standing Hip Abduction';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Keeping your foot flexed and toes forward, slowly lift the outer leg to the side.' FROM exercises WHERE title='Standing Hip Abduction';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Hold for 2 seconds at the top, then slowly lower back down.' FROM exercises WHERE title='Standing Hip Abduction';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Complete all reps on one side before switching.' FROM exercises WHERE title='Standing Hip Abduction';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Abduction' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Abduction' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Abduction' AND p.name='Knee Osteoarthritis';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Ankle Pumps',
 'A bedside circulatory exercise that activates the calf muscle pump to prevent venous stasis and deep vein thrombosis. Essential for post-operative and bed-bound elderly patients.',
 4, 20, 0, 15, 'easy', 'acute',
 'Can be performed lying or sitting. Encourage slow, full range. If performed lying, elevate heels slightly on a pillow. Perform hourly when on bed rest.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Lie on your back or sit comfortably with legs extended.' FROM exercises WHERE title='Ankle Pumps';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Slowly pull both feet up toward you (dorsiflexion) as far as comfortable.' FROM exercises WHERE title='Ankle Pumps';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Hold for 2 seconds, then slowly push both feet away (plantarflexion) as far as comfortable.' FROM exercises WHERE title='Ankle Pumps';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Continue in a slow, rhythmic pumping motion.' FROM exercises WHERE title='Ankle Pumps';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Ankle Pumps' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Ankle Pumps' AND p.name='General Deconditioning';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Seated Knee Extension',
 'A low-load quadriceps strengthening exercise performed from a chair — safe for patients who cannot perform standing exercises. Slows age-related sarcopenia in the quadriceps.',
 3, 12, 0, 45, 'easy', 'subacute',
 'Use slow, controlled movement. Hold at full extension for 2–3 seconds. Avoid locking the knee forcefully. Can be progressed with a light ankle weight (0.5–2 kg).');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit upright near the front of a firm chair, thighs supported, feet flat on the floor.' FROM exercises WHERE title='Seated Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Slowly straighten one knee until the leg is as level as comfortable.' FROM exercises WHERE title='Seated Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Hold for 2–3 seconds with the quad contracted.' FROM exercises WHERE title='Seated Knee Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Slowly lower the foot back to the floor. Alternate legs.' FROM exercises WHERE title='Seated Knee Extension';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Knee Extension' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Knee Extension' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Knee Extension' AND p.name='Hip Fracture';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Tandem Stance',
 'A progressive static balance exercise where the feet are placed heel-to-toe in a narrow line. Directly trains the vestibular and somatosensory balance systems to reduce fall risk.',
 3, 1, 30, 30, 'medium', 'functional',
 'Stand next to a wall or sturdy surface for safety. Progress: parallel feet → semi-tandem (feet at 45°) → full tandem → tandem with eyes closed. Time each attempt.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand next to a wall or counter with your arm nearby for safety.' FROM exercises WHERE title='Tandem Stance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Place one foot directly in front of the other, heel touching toe (like a tightrope).' FROM exercises WHERE title='Tandem Stance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Hold this position for 30 seconds, keeping your gaze fixed on a point ahead.' FROM exercises WHERE title='Tandem Stance';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Switch which foot is in front for the next set.' FROM exercises WHERE title='Tandem Stance';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tandem Stance' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tandem Stance' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tandem Stance' AND p.name='General Deconditioning';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Mini Squat (with Support)',
 'A partial squat to 30–45° of knee flexion performed at a stable surface. Builds functional lower limb strength for stair climbing, rising from chairs, and daily activities.',
 3, 10, 0, 60, 'medium', 'subacute',
 'Do not progress below 45° in patients with knee osteoarthritis or hip replacement. Ensure the knee tracks over the second toe throughout. Both feet should remain flat on the floor.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand facing a kitchen counter or the back of a sturdy chair, holding lightly for balance.' FROM exercises WHERE title='Mini Squat (with Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'With feet shoulder-width apart and toes slightly turned out, inhale.' FROM exercises WHERE title='Mini Squat (with Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Slowly bend both knees to about 30–45°, keeping your heels flat on the floor.' FROM exercises WHERE title='Mini Squat (with Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Pause for 1 second at the bottom, then push through both heels to return to standing.' FROM exercises WHERE title='Mini Squat (with Support)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Mini Squat (with Support)' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Mini Squat (with Support)' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Mini Squat (with Support)' AND p.name='Osteoporosis';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Shoulder Rolls',
 'A gentle active mobility exercise for the shoulder girdle and thoracic spine. Relieves postural tension from prolonged sitting, improves thoracic extension, and reduces kyphotic posture in the elderly.',
 2, 10, 0, 20, 'easy', 'acute',
 'Perform both forward and backward rolls. Encourage full, slow, circular movement. Can be performed seated or standing. Ideal warm-up before upper extremity exercises.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Sit or stand upright with arms relaxed at your sides.' FROM exercises WHERE title='Shoulder Rolls';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Slowly roll both shoulders upward, then backward, then downward in a large circle.' FROM exercises WHERE title='Shoulder Rolls';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Complete 10 backward rolls, then reverse direction for 10 forward rolls.' FROM exercises WHERE title='Shoulder Rolls';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Shoulder Rolls' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Shoulder Rolls' AND p.name='Osteoporosis';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Step-Ups (Low Step)',
 'A functional exercise that trains stair climbing mechanics, single-leg stability, and quadriceps strength. Directly transfers to daily life and is a key milestone before discharge home.',
 3, 8, 0, 60, 'medium', 'functional',
 'Use a single step of 10–15 cm height (standard step). Ensure adequate handrail support is available. Lead with the stronger leg up, weaker leg down. Monitor for knee pain beyond 3/10.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Stand facing a low step with a handrail or wall to the side for safety.' FROM exercises WHERE title='Step-Ups (Low Step)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Place your stronger foot fully on the step.' FROM exercises WHERE title='Step-Ups (Low Step)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Push through the heel of the stepping foot to straighten the leg and bring both feet onto the step.' FROM exercises WHERE title='Step-Ups (Low Step)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Slowly lower the trailing foot back to the ground, then bring the lead foot down.' FROM exercises WHERE title='Step-Ups (Low Step)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Step-Ups (Low Step)' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Step-Ups (Low Step)' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Step-Ups (Low Step)' AND p.name='General Deconditioning';

-- ──────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, description, sets, reps, duration_sec, rest_sec, difficulty, phase, notes) VALUES
('Grip Strengthening',
 'A hand and forearm exercise using a soft foam ball or therapy putty. Maintains grip strength for daily tasks such as opening jars, using utensils, and preventing falls during transfers.',
 3, 15, 0, 30, 'easy', 'functional',
 'Use a soft foam ball or medium-resistance therapy putty. Progress to stiffer putty as tolerated. Also perform finger extension (spreading fingers against resistance band) to maintain balance.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 1, 'Hold a soft foam ball or therapy putty in one hand.' FROM exercises WHERE title='Grip Strengthening';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 2, 'Squeeze firmly for 3 seconds, then slowly release over 3 seconds.' FROM exercises WHERE title='Grip Strengthening';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 3, 'Rest for 1–2 seconds between each squeeze.' FROM exercises WHERE title='Grip Strengthening';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text) SELECT id, 4, 'Complete all reps on one hand before switching.' FROM exercises WHERE title='Grip Strengthening';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Grip Strengthening' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Grip Strengthening' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Grip Strengthening' AND p.name='Osteoporosis';
`

const seedGeriatric2 = `
-- ── NL translations for existing 12 geriatric exercises ──────────────────────

UPDATE exercises SET
  title_nl='Opstaan uit Stoel',
  description_nl='De meest functionele oefening voor ouderen. Traint quadriceps, glutealen en kuitspieren en verbetert het zelfstandig opstaan.',
  notes_nl='Gebruik een stevige stoel zonder armleuningen. Begin met handen op de dijen; bouw af naar armen gekruist. 2 sec omhoog, 3 sec neer.'
WHERE title='Sit-to-Stand' AND title_nl='';

UPDATE instructions SET text_nl='Zit aan de voorrand van een stevige stoel, voeten plat, heupbreedte.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Sit-to-Stand') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Leun licht naar voren zodat uw neus boven uw tenen is.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Sit-to-Stand') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Duw door uw hielen om volledig rechtop te staan.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Sit-to-Stand') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Pauzeer bovenaan, laat u langzaam zakken over 3 seconden.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Sit-to-Stand') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Raak de stoel licht aan voor de volgende herhaling.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Sit-to-Stand') AND step_number=5 AND text_nl='';

UPDATE exercises SET
  title_nl='Kuitheffen (Staand)',
  description_nl='Versterkt de kuitspieren voor propulsie bij het lopen, verbetert de doorbloeding en vermindert het risico op vallen.',
  notes_nl='Houd een stoel vast voor steun. Bouw af naar eenbeen. Langzame, gecontroleerde beweging.'
WHERE title='Heel Raises (Standing)' AND title_nl='';

UPDATE instructions SET text_nl='Sta achter een stoel met beide handen op de rugleuning.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Heel Raises (Standing)') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Kom langzaam op de ballen van uw voeten over 2 seconden.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Heel Raises (Standing)') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Houd 2 seconden vast aan de top.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Heel Raises (Standing)') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Laat langzaam zakken over 3 seconden.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Heel Raises (Standing)') AND step_number=4 AND text_nl='';

UPDATE exercises SET
  title_nl='Zittend Marcheren',
  description_nl='Traint heupflexoren en verbetert het looppatroon vanuit een veilige zittende positie. Ideaal voor bedlegerige of kwetsbare ouderen.',
  notes_nl='Zit rechtop. Verhoog de kniehoogte geleidelijk. Kan worden gecombineerd met armzwaai.'
WHERE title='Seated Marching' AND title_nl='';

UPDATE instructions SET text_nl='Zit rechtop op het voorste deel van de stoel, voeten plat op de grond.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Seated Marching') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Hef de rechter knie omhoog alsof u marcheert, houd 1 seconde vast.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Seated Marching') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Laat de rechter voet neer en hef de linker knie op.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Seated Marching') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Ga door in een gelijkmatig ritme terwijl u de romp recht houdt.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Seated Marching') AND step_number=4 AND text_nl='';

UPDATE exercises SET
  title_nl='Muur Opdrukken',
  description_nl='Een staande push-up variant die borstspieren, schouders en triceps versterkt met minimale belasting op polsen en schoudergewrichten.',
  notes_nl='Varieer de afstand van de muur voor meer of minder weerstand. Houd de romp gespannen.'
WHERE title='Wall Push-Ups' AND title_nl='';

UPDATE instructions SET text_nl='Sta op armlengte afstand van een muur, handen schouderbreedte op muurborsthoogte.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Wall Push-Ups') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Buig de ellebogen langzaam om het lichaam naar de muur te brengen.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Wall Push-Ups') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Houd 1 seconde vast, duw dan terug naar de startpositie.' WHERE exercise_id=(SELECT id FROM exercises WHERE title='Wall Push-Ups') AND step_number=3 AND text_nl='';

UPDATE exercises SET
  title_nl='Staande Heupabductie',
  description_nl='Versterkt de heupabductoren voor zijdelingse stabiliteit bij het lopen en het voorkomen van vallen.',
  notes_nl='Houd een stoel vast voor balanssteun. Houd het been recht, til niet hoger dan 45 graden.'
WHERE title='Standing Hip Abduction' AND title_nl='';

UPDATE exercises SET
  title_nl='Enkelpompen',
  description_nl='Bevordert de doorbloeding in benen en voeten, vermindert zwelling en activeert de kuitspierpomp.',
  notes_nl='Kan worden uitgevoerd liggend of zittend. Ideaal na operaties of langdurig bedrust.'
WHERE title='Ankle Pumps' AND title_nl='';

UPDATE exercises SET
  title_nl='Zittende Knie-extensie',
  description_nl='Isoleert de quadriceps voor versterking zonder gewichtsbelasting. Essentieel na knievervanging of bij ernstige knieartrose.',
  notes_nl='Hou de enkel geflecteerd voor meer quadricepsactivatie. Vermijd hyperextensie van de knie.'
WHERE title='Seated Knee Extension' AND title_nl='';

UPDATE exercises SET
  title_nl='Tandem Stand',
  description_nl='Uitdagende evenwichtsoefening waarbij de voeten in een tandem (teen-hiel) opstelling worden geplaatst om mediolaterale stabiliteit te trainen.',
  notes_nl='Begin naast een aanrecht of stoel. Bouw op van 10 naar 30 seconden. Wissel de voorste voet af.'
WHERE title='Tandem Stance' AND title_nl='';

UPDATE exercises SET
  title_nl='Mini Kniebuiging (met Steun)',
  description_nl='Een functionele knieoefening die quadriceps, glutealen en kuitspieren traint met minimale kniebelasting door de beperkte bewegingsuitslag.',
  notes_nl='Maak een rechte rug, stuur de knieën boven de tweede teen. Niet dieper dan 60 graden knieflexie.'
WHERE title='Mini Squat (with Support)' AND title_nl='';

UPDATE exercises SET
  title_nl='Schoudercirkels',
  description_nl='Zachte actieve mobiliteitsoefening voor de schoudergordel en borstwervelkolom. Verlicht posturale spanning door langdurig zitten.',
  notes_nl='Voer zowel voorwaartse als achterwaartse cirkels uit. Trage, grote cirkelbewegingen.'
WHERE title='Shoulder Rolls' AND title_nl='';

UPDATE exercises SET
  title_nl='Stap Omhoog (Lage Trede)',
  description_nl='Functionele oefening die traplopen, eenbeen stabiliteit en quadricepskracht traint.',
  notes_nl='Gebruik een trede van 10-15 cm. Leid met het sterkere been omhoog, zwakkere been omlaag.'
WHERE title='Step-Ups (Low Step)' AND title_nl='';

UPDATE exercises SET
  title_nl='Grijpkracht Versterking',
  description_nl='Hand- en onderarmoefening met een zachte schuimbal of therapiekit. Behoudt grijpkracht voor dagelijkse taken.',
  notes_nl='Gebruik een zachte schuimbal of medium weerstand therapiekit. Voer ook vingerextensie uit.'
WHERE title='Grip Strengthening' AND title_nl='';

-- ── 30 new geriatric exercises ────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Single Leg Stand (Chair Support)',
 'Eenbeen Stand (Stoelsteun)',
 'A static balance exercise that challenges mediolateral stability by standing on one leg while holding a chair. Core to any falls-prevention programme.',
 'Statische evenwichtsoefening die mediolaterale stabiliteit uitdaagt door op één been te staan met stoelsteun. Kernonderdeel van elk valpreventie-programma.',
 'https://upload.wikimedia.org/wikipedia/commons/thumb/b/b1/Proprioception_image-01.jpg/640px-Proprioception_image-01.jpg',
 3, 0, 20, 30, 'medium', 'functional',
 'Hold chair back lightly with fingertips only — resist leaning. Progress to fingertip → no hands → eyes closed. Aim for 30 s per leg without chair.',
 'Houd stoelrugleuning licht vast met vingertips. Bouw af naar geen handen, dan ogen dicht. Streef naar 30 sec per been.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand behind a sturdy chair with both hands resting lightly on the back.', 'Sta achter een stevige stoel met beide handen licht op de rugleuning.' FROM exercises WHERE title='Single Leg Stand (Chair Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Shift your weight onto your left foot and slowly lift your right foot a few centimetres off the floor.', 'Verplaats uw gewicht naar de linkervoet en hef de rechtervoet langzaam enkele centimeters op.' FROM exercises WHERE title='Single Leg Stand (Chair Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold for the required duration while keeping your hips level and core engaged.', 'Houd de vereiste duur vast terwijl u de heupen gelijk houdt en de romp gespannen.' FROM exercises WHERE title='Single Leg Stand (Chair Support)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Place your foot down and repeat on the other side.', 'Zet uw voet neer en herhaal aan de andere kant.' FROM exercises WHERE title='Single Leg Stand (Chair Support)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Stand (Chair Support)' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Stand (Chair Support)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Stand (Chair Support)' AND p.name='Hip Fracture';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Heel-Toe Walking',
 'Hiel-Teen Lopen',
 'A dynamic balance exercise where each step places the heel of one foot directly in front of the toes of the other. Improves gait control and mediolateral balance.',
 'Dynamische evenwichtsoefening waarbij elke stap de hiel direct voor de teen van de andere voet plaatst. Verbetert looppatroon en mediolaterale balans.',
 '',
 3, 10, 0, 45, 'medium', 'functional',
 'Walk alongside a wall for safety. 10 steps = 1 rep. Count each heel-toe step. Stop if patient grabs the wall more than once.',
 'Loop langs een muur voor veiligheid. 10 stappen = 1 herhaling. Stop als de patiënt meer dan eens de muur vastpakt.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand alongside a wall with one hand lightly touching it for safety.', 'Sta langs een muur met één hand licht aanrakend voor veiligheid.' FROM exercises WHERE title='Heel-Toe Walking';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Step forward placing the heel of your front foot directly touching the toes of your back foot.', 'Stap naar voren en plaats de hiel van uw voorste voet direct voor de teen van uw achterste voet.' FROM exercises WHERE title='Heel-Toe Walking';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Continue walking in a straight line for 10 steps, then turn and return.', 'Loop 10 stappen rechtdoor, draai dan om en keer terug.' FROM exercises WHERE title='Heel-Toe Walking';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel-Toe Walking' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel-Toe Walking' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Heel-Toe Walking' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Lateral Weight Shifts',
 'Zijwaartse Gewichtsoverdracht',
 'A foundational balance exercise that trains the weight-shifting ability needed for safe stepping and gait. Particularly important after hip fracture.',
 'Fundamentele evenwichtsoefening die gewichtsoverdracht traint voor veilig stappen. Bijzonder belangrijk na een heupfractuur.',
 '',
 3, 10, 0, 30, 'easy', 'subacute',
 'Stand beside a chair or counter. Progress from 2-hand support to 1-hand to no support.',
 'Sta naast een stoel of aanrecht. Bouw af van 2-hand steun naar 1-hand naar geen steun.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand with feet hip-width apart, hands resting on a chair back.', 'Sta met voeten heupbreedte uit elkaar, handen op de stoelrugleuning.' FROM exercises WHERE title='Lateral Weight Shifts';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Slowly shift your weight to the right until your left foot feels light.', 'Verplaats uw gewicht langzaam naar rechts totdat uw linkervoet licht aanvoelt.' FROM exercises WHERE title='Lateral Weight Shifts';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then slowly shift to the left side. That is 1 rep.', 'Houd 2 seconden vast, verplaats dan langzaam naar links. Dat is 1 herhaling.' FROM exercises WHERE title='Lateral Weight Shifts';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Weight Shifts' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Weight Shifts' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Weight Shifts' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Side Stepping',
 'Zijdelings Stappen',
 'A dynamic lateral gait exercise that trains hip abductor strength and balance simultaneously. Prepares patients for obstacle avoidance and turning.',
 'Dynamische zijwaartse loopopdracht die heupabductorkracht en balans tegelijk traint. Bereidt patiënten voor op obstakels ontwijken.',
 '',
 3, 10, 0, 45, 'medium', 'functional',
 'Use a resistance band around the ankles for added challenge. 10 steps left + 10 steps right = 1 set.',
 'Gebruik een weerstandsband rond de enkels voor extra uitdaging. 10 stappen links + 10 rechts = 1 set.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand with feet together beside a clear corridor, hands on hips or arms out for balance.', 'Sta met voeten bij elkaar in een vrije gang, handen op heupen voor balans.' FROM exercises WHERE title='Side Stepping';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Step sideways with your right foot, then bring the left foot to meet it.', 'Stap zijwaarts met de rechtervoet, breng dan de linkervoet ernaartoe.' FROM exercises WHERE title='Side Stepping';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Continue for 10 steps right, then return 10 steps left.', 'Ga door voor 10 stappen naar rechts, keer dan terug met 10 stappen naar links.' FROM exercises WHERE title='Side Stepping';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side Stepping' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side Stepping' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Supine Hip Bridge',
 'Ruglig Heupbrug',
 'A fundamental glute and core strengthening exercise performed lying on the back. Safe for most post-operative hip patients and effective for lumbar stabilization.',
 'Fundamentele gluteus- en rompversterkingsoefening in rugligging. Veilig voor de meeste postoperatieve heuppen en effectief voor lumbale stabilisatie.',
 '',
 3, 12, 0, 45, 'easy', 'subacute',
 'Keep feet flat and hip-width apart. Do not hyperextend the lumbar spine at the top. Progress to single-leg bridge.',
 'Houd voeten plat en heupbreedte. Geen hyperextensie van de lendenwervels bovenaan. Bouw op naar eenbeen brug.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Lie on your back with knees bent, feet flat on the floor hip-width apart.', 'Lig op uw rug met gebogen knieën, voeten plat op de vloer, heupbreedte.' FROM exercises WHERE title='Supine Hip Bridge';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Tighten your glutes and core, then press through your heels to lift your hips off the floor.', 'Span uw bilspieren en buikspieren aan, duw door uw hielen om uw heupen op te tillen.' FROM exercises WHERE title='Supine Hip Bridge';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold at the top for 2 seconds — hips, knees, and shoulders should form a straight line.', 'Houd bovenaan 2 seconden vast — heupen, knieën en schouders vormen een rechte lijn.' FROM exercises WHERE title='Supine Hip Bridge';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Slowly lower your hips back to the floor over 3 seconds.', 'Laat uw heupen langzaam terug naar de vloer over 3 seconden.' FROM exercises WHERE title='Supine Hip Bridge';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Supine Hip Bridge' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Supine Hip Bridge' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Supine Hip Bridge' AND p.name='Hip Fracture';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Side-Lying Clamshell',
 'Zijlig Heupabductie (Clamshell)',
 'A hip external rotator and abductor exercise performed in side-lying. Protects the knee and hip by improving gluteus medius activation.',
 'Heupbuitenrotator- en abductoroefening in zijligging. Beschermt knie en heup door betere gluteus medius-activatie.',
 '',
 3, 15, 0, 30, 'easy', 'subacute',
 'Place a resistance band just above the knees for progression. Keep the pelvis still — only the top knee moves.',
 'Gebruik een weerstandsband net boven de knieën voor progressie. Houd het bekken stil — alleen de bovenste knie beweegt.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Lie on your side with hips stacked, knees bent to about 45 degrees.', 'Lig op uw zij met gestapelde heupen, knieën gebogen tot circa 45 graden.' FROM exercises WHERE title='Side-Lying Clamshell';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keeping your feet together, rotate the top knee upward like a clamshell opening.', 'Houd uw voeten bij elkaar en roteer de bovenste knie omhoog als een openende schelp.' FROM exercises WHERE title='Side-Lying Clamshell';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold for 2 seconds at the top, then slowly lower. Do not let the pelvis roll back.', 'Houd 2 seconden bovenaan, laat dan langzaam zakken. Laat het bekken niet naar achteren rollen.' FROM exercises WHERE title='Side-Lying Clamshell';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side-Lying Clamshell' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side-Lying Clamshell' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Side-Lying Clamshell' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Standing Hip Extension',
 'Staande Heupextensie',
 'Targets the gluteus maximus and hamstrings in a functional standing position. Essential for push-off during gait and stair climbing.',
 'Richt zich op de gluteus maximus en hamstrings in staande positie. Essentieel voor afzet bij het lopen en traplopen.',
 '',
 3, 12, 0, 30, 'easy', 'functional',
 'Hold chair for balance. Keep the trunk upright — do not lean forward. Keep the exercising knee straight.',
 'Houd stoel vast voor balans. Houd de romp rechtop. Houd het oefenbeen gestrekt.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand behind a chair with both hands on the back for support.', 'Sta achter een stoel met beide handen op de rugleuning.' FROM exercises WHERE title='Standing Hip Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keep your back straight, squeeze your right glute and move the leg backwards about 20 cm.', 'Houd de rug recht, span de rechter bil aan en beweeg het been circa 20 cm naar achteren.' FROM exercises WHERE title='Standing Hip Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then slowly bring the leg back. Complete all reps before switching sides.', 'Houd 2 seconden, breng het been terug. Voltooi alle herhalingen voor de andere kant.' FROM exercises WHERE title='Standing Hip Extension';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Extension' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Extension' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Extension' AND p.name='Falls Prevention';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Standing Hamstring Curl',
 'Staande Hamstring Krul',
 'Strengthens the hamstrings to support knee stability and hip extension during gait. Often neglected in older adult exercise programmes.',
 'Versterkt de hamstrings voor kniestabiliteit en heupextensie bij het lopen.',
 '',
 3, 12, 0, 30, 'medium', 'functional',
 'Use ankle weights for progression. Keep the thigh vertical and avoid forward trunk lean.',
 'Gebruik enkels gewichten voor progressie. Houd het dijbeen verticaal.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand behind a chair, holding the back for support.', 'Sta achter een stoel met de handen op de rugleuning.' FROM exercises WHERE title='Standing Hamstring Curl';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Bend the right knee to bring the heel toward the buttock, keeping the thigh perpendicular to the floor.', 'Buig de rechter knie om de hiel naar de bil te brengen, dijbeen loodrecht op de vloer.' FROM exercises WHERE title='Standing Hamstring Curl';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then slowly lower. Repeat on the left side.', 'Houd 2 seconden vast, laat dan langzaam zakken. Herhaal links.' FROM exercises WHERE title='Standing Hamstring Curl';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hamstring Curl' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hamstring Curl' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hamstring Curl' AND p.name='Knee Osteoarthritis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Single Leg Calf Raise',
 'Eenbeen Kuitheffen',
 'Progression of bilateral calf raise. Trains single-leg push-off power, proprioception, and ankle stability — directly relevant for safe stair negotiation.',
 'Progressie van tweebeen kuitheffen. Traint eenbeen-afzetpower, proprioceptie en enkelstabiliteit.',
 '',
 3, 10, 0, 45, 'medium', 'functional',
 'Only attempt when bilateral calf raise is easy. Keep the non-exercising foot just off the floor. Use chair for safety.',
 'Alleen als tweebeen kuitheffen makkelijk is. Houd de andere voet net van de grond. Stoel voor veiligheid.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand on your right foot beside a chair, left foot just hovering off the floor.', 'Sta op uw rechtervoet naast een stoel, linkervoet net van de vloer.' FROM exercises WHERE title='Single Leg Calf Raise';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Rise slowly onto the ball of your right foot over 2 seconds, hold 2 seconds at the top.', 'Kom langzaam op de bal van de rechtervoet over 2 seconden, houd 2 seconden bovenaan.' FROM exercises WHERE title='Single Leg Calf Raise';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Lower slowly over 3 seconds. Complete all reps before switching feet.', 'Laat langzaam zakken over 3 seconden. Alle herhalingen voor de wissel.' FROM exercises WHERE title='Single Leg Calf Raise';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Calf Raise' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Calf Raise' AND p.name='Osteoporosis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Single Leg Calf Raise' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Bicep Curls',
 'Zittende Bicepkrullen',
 'Upper arm strengthening exercise for daily activities such as carrying shopping bags, lifting objects, and transfers. Safe for frail elderly with minimal joint stress.',
 'Bovenarmoefening voor dagelijkse activiteiten zoals boodschappen dragen en transfers. Veilig voor kwetsbare ouderen.',
 '',
 3, 12, 0, 30, 'easy', 'functional',
 'Use light dumbbells (0.5–2 kg) or filled water bottles. Keep elbows close to sides. Avoid swinging the trunk.',
 'Gebruik lichte dumbells (0,5–2 kg) of gevulde waterflessen. Ellebogen dicht bij het lichaam. Geen rompslingering.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright on a chair with a light weight in each hand, arms hanging by your sides, palms facing forward.', 'Zit rechtop op een stoel met een licht gewicht in elke hand, armen langs het lichaam, handpalmen naar voren.' FROM exercises WHERE title='Seated Bicep Curls';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Bend both elbows to bring the weights toward your shoulders over 2 seconds.', 'Buig beide ellebogen om de gewichten naar uw schouders te brengen in 2 seconden.' FROM exercises WHERE title='Seated Bicep Curls';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Slowly lower the weights back down over 3 seconds.', 'Laat de gewichten langzaam zakken over 3 seconden.' FROM exercises WHERE title='Seated Bicep Curls';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Bicep Curls' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Bicep Curls' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Resistance Band Row (Seated)',
 'Weerstandsband Roeien (Zittend)',
 'Strengthens the mid-back, rhomboids, and rear deltoids to counteract the forward-rounded posture common in elderly patients with osteoporosis.',
 'Versterkt de mid-rug, romboïden en achterste deltaspieren om de voorwaarts geronde houding te corrigeren.',
 'https://upload.wikimedia.org/wikipedia/commons/0/02/Trenirovachni_lastici_set.JPG',
 3, 12, 0, 45, 'easy', 'functional',
 'Loop band around door handle or table leg. Pull shoulder blades together at end range. Control the return.',
 'Loop band om deurklink of tafelpoot. Trek schouderbladen samen aan het einde. Controleer de terugweg.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit on a chair and loop a resistance band around a stable anchor at waist height.', 'Zit op een stoel en loop een weerstandsband om een stabiel ankerpunt op taillehoogte.' FROM exercises WHERE title='Resistance Band Row (Seated)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Hold one end of the band in each hand, arms extended and elbows slightly bent.', 'Houd een uiteinde van de band in elke hand, armen gestrekt en ellebogen licht gebogen.' FROM exercises WHERE title='Resistance Band Row (Seated)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Pull both hands toward your lower ribs, squeezing your shoulder blades together.', 'Trek beide handen naar uw onderste ribben en knijp de schouderbladen samen.' FROM exercises WHERE title='Resistance Band Row (Seated)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Hold 2 seconds, then slowly extend arms back to start.', 'Houd 2 seconden vast, strek de armen dan langzaam terug.' FROM exercises WHERE title='Resistance Band Row (Seated)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Resistance Band Row (Seated)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Resistance Band Row (Seated)' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Shoulder External Rotation (Band)',
 'Schouderbuitenrotatie (Band)',
 'Targets the rotator cuff external rotators, crucial for shoulder stability and overhead function. Corrects internal rotation dominance from prolonged sitting.',
 'Richt zich op de buitenrotatoren van de rotatorenmanchet voor schouderstabiliteit en correctie van interne rotatiedominantie.',
 '',
 3, 12, 0, 30, 'easy', 'functional',
 'Elbow at 90 degrees, tucked to side. Use a folded towel between elbow and body. Only rotate, do not shrug.',
 'Elleboog op 90 graden, tegen het lichaam. Gebruik een gevouwen handdoek. Alleen roteren, niet optrekken.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand sideways to a resistance band anchor. Hold the band with the near hand, elbow bent 90 degrees against your side.', 'Sta zijwaarts naar een weerstandsband-ankerpunt. Houd de band met de dichtstbijzijnde hand, elleboog 90 graden tegen het lichaam.' FROM exercises WHERE title='Shoulder External Rotation (Band)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keeping the elbow fixed, rotate the forearm outward as far as comfortable.', 'Houd de elleboog gefixeerd, roteer de onderarm naar buiten zover comfortabel.' FROM exercises WHERE title='Shoulder External Rotation (Band)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then return slowly. Complete all reps before switching sides.', 'Houd 2 seconden vast, keer langzaam terug. Alle herhalingen voor wissel.' FROM exercises WHERE title='Shoulder External Rotation (Band)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Shoulder External Rotation (Band)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Shoulder External Rotation (Band)' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Wall Angels',
 'Muurengelen',
 'A postural correction exercise that opens the chest, activates the lower trapezius, and stretches the pectoral muscles. Counteracts the hunched posture of ageing.',
 'Houdingscorrectieoefening die de borst opent en de lagere trapezius activeert. Tegengaan van voorovergebogen ouderdomshouding.',
 '',
 2, 10, 0, 30, 'easy', 'functional',
 'Stand with heels, buttocks, shoulders, and head all touching the wall. Move arms only within the range where contact with wall is maintained.',
 'Hiel, billen, schouders en hoofd raken de muur. Beweeg armen alleen zolang contact behouden blijft.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand with your back against a wall, feet 5–10 cm from the base. Press your lower back, shoulders, and head against the wall.', 'Sta met de rug tegen een muur, voeten 5-10 cm van de muur. Druk onderrug, schouders en hoofd tegen de muur.' FROM exercises WHERE title='Wall Angels';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Raise both arms to shoulder height, elbows bent 90 degrees (goalpost position), keeping arms in contact with the wall.', 'Hef beide armen op schouderhoogte, ellebogen 90 graden gebogen (doelpaalstand), armen in contact met de muur.' FROM exercises WHERE title='Wall Angels';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Slowly slide both arms up above your head as far as possible without losing contact with the wall.', 'Schuif beide armen langzaam omhoog boven uw hoofd zover mogelijk zonder contact te verliezen.' FROM exercises WHERE title='Wall Angels';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Return slowly to the start position. That is 1 rep.', 'Keer langzaam terug naar de startpositie. Dat is 1 herhaling.' FROM exercises WHERE title='Wall Angels';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wall Angels' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wall Angels' AND p.name='Osteoporosis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wall Angels' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Hamstring Stretch',
 'Zittende Hamstring Rek',
 'A safe, gentle hamstring and sciatic nerve mobilization exercise suitable for patients who cannot perform floor-based stretches.',
 'Veilige, zachte hamstringrek geschikt voor patiënten die geen vloeroefeningen kunnen uitvoeren.',
 '',
 3, 0, 30, 20, 'easy', 'acute',
 'Do not force. Patient should feel a pull in the back of the thigh, not pain. Can be done with a towel loop around the foot.',
 'Niet forceren. Patiënt moet trek in de achterkant van het dijbeen voelen, geen pijn.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit on the edge of a chair with the right leg extended in front, heel on the floor, toes pointing up.', 'Zit op de rand van een stoel met het rechter been gestrekt, hiel op de vloer, tenen omhoog.' FROM exercises WHERE title='Seated Hamstring Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keep the back straight and slowly lean your trunk forward from the hips until you feel a stretch in the back of the thigh.', 'Houd de rug recht en leun langzaam vanuit de heupen voorover tot u een rek voelt achter het dijbeen.' FROM exercises WHERE title='Seated Hamstring Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold for 30 seconds, then sit upright and repeat on the left side.', 'Houd 30 seconden vast, zit dan rechtop en herhaal links.' FROM exercises WHERE title='Seated Hamstring Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hamstring Stretch' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hamstring Stretch' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hamstring Stretch' AND p.name='Hip Fracture';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Standing Hip Flexor Stretch',
 'Staande Heupbuiger Rek',
 'Releases tight hip flexors that contribute to anterior pelvic tilt, lower back pain, and reduced stride length in elderly patients.',
 'Verlost strakke heupbuigers die bijdragen aan anterieure bekkenkanteling, lage rugpijn en verminderde staplengte bij ouderen.',
 '',
 3, 0, 30, 20, 'easy', 'functional',
 'Hold chair or wall. Keep the trunk upright — avoid arching the back. Posterior pelvic tilt prior to the lunge.',
 'Houd stoel of muur vast. Romp rechtop. Posterieure bekkenkanteling voorafgaand aan de lunge.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand beside a chair and take a long step forward with the right foot into a split stance.', 'Sta naast een stoel en zet een grote stap naar voren met de rechtervoet in gespreide stand.' FROM exercises WHERE title='Standing Hip Flexor Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keep the back leg straight, tuck the tailbone under, and shift your weight forward until you feel a stretch in the front of the back hip.', 'Houd het achterbeen gestrekt, kantel het bekken naar achteren en schuif gewicht naar voren tot u rek voelt in de voorkant van de achterheupen.' FROM exercises WHERE title='Standing Hip Flexor Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 30 seconds, step back, and repeat on the other side.', 'Houd 30 seconden, stap terug en herhaal de andere kant.' FROM exercises WHERE title='Standing Hip Flexor Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Flexor Stretch' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Standing Hip Flexor Stretch' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Thoracic Extension over Chair',
 'Borstwervelstrekking op Stoel',
 'Mobilises the thoracic spine into extension to counteract the hyperkyphosis common in osteoporosis and elderly patients. Improves upright posture and lung capacity.',
 'Mobiliseert de borstwervelkolom in extensie om hyperkyfose te corrigeren. Verbetert rechtopstaande houding en longcapaciteit.',
 '',
 2, 5, 0, 45, 'easy', 'subacute',
 'Roll a small towel to place at the apex of kyphosis. Support the neck with hands. Should feel like a pleasant stretch, not pain.',
 'Rol een kleine handdoek om op het kyfose-hoogtepunt te plaatsen. Ondersteun de nek. Aangenaam gevoel, geen pijn.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit in a sturdy chair with a rolled towel placed across the upper back at shoulder-blade level.', 'Zit in een stevige stoel met een gerolde handdoek op de bovenrug ter hoogte van de schouderbladen.' FROM exercises WHERE title='Thoracic Extension over Chair';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Clasp hands behind the neck to support the head.', 'Vouw handen achter de nek voor hoofdsteun.' FROM exercises WHERE title='Thoracic Extension over Chair';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Gently extend the upper back over the towel, looking up at the ceiling. Hold 5 seconds.', 'Strek de bovenrug voorzichtig over de handdoek, kijk omhoog naar het plafond. Houd 5 seconden.' FROM exercises WHERE title='Thoracic Extension over Chair';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Return to upright and repeat.', 'Keer terug naar rechtop en herhaal.' FROM exercises WHERE title='Thoracic Extension over Chair';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Thoracic Extension over Chair' AND p.name='Osteoporosis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Thoracic Extension over Chair' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Thoracic Extension over Chair' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Neck Side Stretch',
 'Zijwaartse Nekrek',
 'Gently stretches the cervical lateral flexors and upper trapezius. Reduces neck pain and tension headaches common in older adults from poor posture.',
 'Rekt de cervicale zijwaartse flexoren en bovenste trapezius. Vermindert nekpijn bij ouderen.',
 '',
 2, 0, 20, 15, 'easy', 'acute',
 'Do not force. Avoid rotating the head. If dizziness occurs, stop immediately. Max 20 seconds hold.',
 'Niet forceren. Geen rotatie van het hoofd. Bij duizeligheid direct stoppen. Max 20 seconden.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright in a chair, shoulders relaxed and level.', 'Zit rechtop in een stoel, schouders ontspannen.' FROM exercises WHERE title='Neck Side Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Gently tilt the right ear toward the right shoulder until a stretch is felt on the left side of the neck.', 'Kantel voorzichtig het rechteroor naar de rechterschouder tot u rek voelt aan de linkerkant van de nek.' FROM exercises WHERE title='Neck Side Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 20 seconds, return to centre, then repeat to the left side.', 'Houd 20 seconden, keer terug naar het midden, herhaal links.' FROM exercises WHERE title='Neck Side Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Neck Side Stretch' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Neck Side Stretch' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Wrist Circles and Flexion',
 'Polscirkels en Flexie',
 'Maintains wrist joint mobility, reduces morning stiffness, and preserves fine motor function for activities of daily living.',
 'Behoudt polsgewrichtsmobiliteit, vermindert ochtendstijfheid en behoudt fijne motoriek.',
 '',
 2, 10, 0, 15, 'easy', 'acute',
 'Perform slowly and within a pain-free range. Also combine with finger opening and closing.',
 'Langzaam uitvoeren binnen pijnvrij bereik. Combineer ook met vinger openen en sluiten.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit with forearms resting on your thighs, wrists just over the edge of the knee.', 'Zit met onderarmen op uw dijen, polsen net over de knie.' FROM exercises WHERE title='Wrist Circles and Flexion';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Make slow circles with both wrists — 10 clockwise, then 10 counter-clockwise.', 'Maak langzame cirkels met beide polsen — 10 met de klok mee, dan 10 tegen de klok in.' FROM exercises WHERE title='Wrist Circles and Flexion';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Then flex the wrist down and extend it up 10 times on each side.', 'Buig vervolgens de pols naar beneden en strek omhoog, 10 keer per kant.' FROM exercises WHERE title='Wrist Circles and Flexion';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wrist Circles and Flexion' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wrist Circles and Flexion' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Wrist Circles and Flexion' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Calf Stretch at Wall',
 'Kuitstrekking aan de Muur',
 'Improves ankle dorsiflexion range required for safe stair descent, getting up from low chairs, and preventing Achilles and plantar fascia issues.',
 'Verbetert enkeldorsiflexie nodig voor veilig traplopen, opstaan en het voorkomen van achillespees- en plantairfasciaproblemen.',
 '',
 3, 0, 30, 20, 'easy', 'acute',
 'Two variations: knee straight (gastrocnemius) and knee slightly bent (soleus). Both are important.',
 'Twee variaties: knie gestrekt (gastrocnemius) en knie licht gebogen (soleus). Beide zijn belangrijk.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand facing a wall at arm''s length, both hands on the wall for support.', 'Sta op armlengte van een muur met beide handen op de muur.' FROM exercises WHERE title='Calf Stretch at Wall';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Step the right foot back about half a metre, keeping the heel flat on the floor.', 'Stap de rechtervoet circa een halve meter naar achteren, hiel plat op de grond.' FROM exercises WHERE title='Calf Stretch at Wall';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Lean forward into the wall, keeping the back leg straight, until a stretch is felt in the calf.', 'Leun naar voren naar de muur, achterbeen gestrekt, tot u rek voelt in de kuit.' FROM exercises WHERE title='Calf Stretch at Wall';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Hold 30 seconds, then switch sides.', 'Houd 30 seconden vast, wissel dan van kant.' FROM exercises WHERE title='Calf Stretch at Wall';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Calf Stretch at Wall' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Calf Stretch at Wall' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Diaphragmatic Breathing',
 'Middenrifsademhaling',
 'Activates the diaphragm as the primary breathing muscle, reduces accessory muscle overuse, and improves thoracic cage expansion. Essential for deconditioning and Parkinson''s.',
 'Activeert het middenrif als primaire ademhalingsspier, vermindert overbelasting van hulpspieren en verbetert thoraxexpansie.',
 'https://upload.wikimedia.org/wikipedia/commons/9/9c/Diaphragmatic_breathing.gif',
 3, 5, 0, 30, 'easy', 'acute',
 'One hand on chest, one on belly. The belly hand should rise; the chest hand should remain relatively still. Exhale slowly through pursed lips.',
 'Één hand op borst, één op buik. De buikhand moet omhoog; de borsthand relatief stil. Langzaam uitademen via getuite lippen.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit comfortably or lie down. Place one hand on your chest and one on your abdomen.', 'Zit comfortabel of ga liggen. Leg één hand op uw borst en één op uw buik.' FROM exercises WHERE title='Diaphragmatic Breathing';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Breathe in slowly through the nose for 4 counts, letting the belly rise while the chest stays still.', 'Adem langzaam in door de neus gedurende 4 tellen, laat de buik rijzen terwijl de borst stilstaat.' FROM exercises WHERE title='Diaphragmatic Breathing';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Exhale slowly through pursed lips for 6 counts, feeling the belly fall.', 'Adem langzaam uit door getuite lippen gedurende 6 tellen, voel de buik zakken.' FROM exercises WHERE title='Diaphragmatic Breathing';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Diaphragmatic Breathing' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Diaphragmatic Breathing' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Pelvic Floor Exercises',
 'Bekkenbodemoefeningen',
 'Strengthens the pelvic floor muscles to reduce urinary incontinence and improve core stability. Often overlooked but highly impactful for quality of life in older adults.',
 'Versterkt de bekkenbodemspierspieren om urine-incontinentie te verminderen en kernstabiliteit te verbeteren.',
 '',
 3, 10, 0, 20, 'easy', 'acute',
 'Contract as if stopping urine flow. Hold 5–10 seconds, relax 5 seconds. Avoid holding breath or squeezing buttocks.',
 'Contract alsof u de urineflow stopt. Houd 5-10 seconden, ontspan 5 seconden. Niet inhouden van adem of billen knijpen.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit or lie comfortably. Empty the bladder beforehand.', 'Zit of lig comfortabel. Leeg de blaas van tevoren.' FROM exercises WHERE title='Pelvic Floor Exercises';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Tighten the pelvic floor muscles as if stopping the flow of urine. Hold for 5–10 seconds.', 'Span de bekkenbodespieren aan alsof u de urineflow stopt. Houd 5-10 seconden.' FROM exercises WHERE title='Pelvic Floor Exercises';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Fully relax for 5 seconds. Breathe normally throughout.', 'Volledig ontspannen gedurende 5 seconden. Normaal ademen.' FROM exercises WHERE title='Pelvic Floor Exercises';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Pelvic Floor Exercises' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Pelvic Floor Exercises' AND p.name='Hip Fracture';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Trunk Rotation',
 'Zittende Romprotatie',
 'Restores rotational mobility in the thoracic spine and trunk, improving gait pattern, reaching ability, and reducing fall risk during turning movements.',
 'Herstelt rotatoire mobiliteit in de borstwervelkolom en romp, verbetert looppatroon en reiken.',
 '',
 2, 10, 0, 20, 'easy', 'subacute',
 'Keep hips square to the front. Only the trunk rotates. Can hold a light pole or cane across shoulders.',
 'Houd heupen recht naar voren. Alleen de romp roteert. Kan een lichte stok op de schouders houden.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright on a chair with arms crossed over the chest.', 'Zit rechtop op een stoel met armen over de borst gekruist.' FROM exercises WHERE title='Seated Trunk Rotation';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keeping the hips still, rotate the trunk to look over the right shoulder as far as comfortable.', 'Houd de heupen stil, roteer de romp om over de rechterschouder te kijken zover comfortabel.' FROM exercises WHERE title='Seated Trunk Rotation';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Return to centre and rotate to the left. That is 1 rep.', 'Keer terug naar het midden en roteer naar links. Dat is 1 herhaling.' FROM exercises WHERE title='Seated Trunk Rotation';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Trunk Rotation' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Trunk Rotation' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Trunk Rotation' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Supine Knee-to-Chest Stretch',
 'Ruglig Knie-naar-Borst Rek',
 'Gently mobilises the lumbar spine and hip flexors in a supine position. Reduces lower back stiffness and morning pain common in elderly patients.',
 'Mobiliseert voorzichtig de lendenwervels en heupbuigers in rugligging. Vermindert lage rugstijfheid.',
 '',
 2, 0, 30, 20, 'easy', 'acute',
 'Pull gently — do not yank the knee. Keep the opposite leg relaxed. Both knees can be drawn up simultaneously for a gentler version.',
 'Zacht trekken, niet rukken. Houd het andere been ontspannen. Beide knieën tegelijk is een zachtere versie.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Lie on your back on a firm bed or exercise mat with both knees bent.', 'Lig op uw rug op een stevig bed of mat met beide knieën gebogen.' FROM exercises WHERE title='Supine Knee-to-Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Bring the right knee toward your chest and clasp both hands around the shin or back of the thigh.', 'Breng de rechter knie naar uw borst en grijp beide handen om het scheenbeen of de achterkant van het dijbeen.' FROM exercises WHERE title='Supine Knee-to-Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Gently pull the knee closer to the chest until a comfortable stretch is felt in the lower back or buttock.', 'Trek de knie voorzichtig dichterbij totdat u comfortabele rek voelt in de lage rug of bil.' FROM exercises WHERE title='Supine Knee-to-Chest Stretch';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Hold 30 seconds, release, and repeat on the other side.', 'Houd 30 seconden vast, laat los en herhaal de andere kant.' FROM exercises WHERE title='Supine Knee-to-Chest Stretch';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Supine Knee-to-Chest Stretch' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Supine Knee-to-Chest Stretch' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Tai Chi Step Practice',
 'Tai Chi Stap Oefening',
 'Simplified weight-shifting and stepping drills based on Tai Chi principles. Highly effective for fall prevention through improved balance, body awareness, and slow controlled movement.',
 'Vereenvoudigde gewichtsoverdrachts- en stapoefeningen gebaseerd op Tai Chi-principes. Zeer effectief voor valpreventie.',
 'https://upload.wikimedia.org/wikipedia/commons/7/7f/Yang-single_%28restoration%29.jpg',
 2, 10, 0, 60, 'medium', 'functional',
 'Move slowly and mindfully. Focus on full weight transfer before stepping. Can be performed in socks on smooth floor.',
 'Langzaam en bewust bewegen. Volledige gewichtsoverdracht voor het stappen. Kan op sokken op gladde vloer.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand with feet shoulder-width apart, knees slightly bent, arms relaxed at sides.', 'Sta met voeten schouderbreedte, knieën licht gebogen, armen ontspannen langs het lichaam.' FROM exercises WHERE title='Tai Chi Step Practice';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Shift all weight to the right foot, then lift the left foot and slowly step forward, placing heel first.', 'Verplaats al het gewicht naar de rechtervoet, hef de linkervoet en stap langzaam naar voren, hiel eerst.' FROM exercises WHERE title='Tai Chi Step Practice';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Transfer weight forward, bring the right foot up to meet the left. That is 1 step cycle.', 'Verplaats gewicht naar voren, breng de rechtervoet naar de linker. Dat is 1 stapcyclus.' FROM exercises WHERE title='Tai Chi Step Practice';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 4, 'Continue for 10 step cycles, moving with slow, deliberate control.', 'Ga door voor 10 stapcycli met langzame, bewuste controle.' FROM exercises WHERE title='Tai Chi Step Practice';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tai Chi Step Practice' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tai Chi Step Practice' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Tai Chi Step Practice' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Marching in Place',
 'Marcheren op de Plaats',
 'A safe, high-repetition cardiovascular and gait-training exercise suitable for patients who cannot walk outdoors. Improves hip flexor activation and stepping coordination.',
 'Veilige cardiovasculaire en looptrainingsoefening voor patiënten die buiten niet kunnen lopen. Verbetert heupflexoractivatie.',
 '',
 3, 0, 60, 30, 'easy', 'functional',
 'Hold chair back lightly. Lift each knee to at least hip height if able. Add arm swing for extra challenge.',
 'Houd stoel licht vast. Hef elke knie minimaal tot heuphoogte. Voeg armzwaai toe voor extra uitdaging.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand behind a chair with hands lightly resting on the back.', 'Sta achter een stoel met handen licht op de rugleuning.' FROM exercises WHERE title='Marching in Place';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Lift the right knee up to hip height, hold briefly, lower it.', 'Hef de rechter knie tot heuphoogte, houd kort vast, laat zakken.' FROM exercises WHERE title='Marching in Place';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Alternate legs in a marching rhythm for the full 60 seconds.', 'Wissel benen af in een marcheerritme gedurende de volle 60 seconden.' FROM exercises WHERE title='Marching in Place';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Marching in Place' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Marching in Place' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Marching in Place' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Shoulder Press',
 'Zittende Schouderduw',
 'Overhead pressing exercise to maintain shoulder elevation strength for activities such as reaching cupboards and lifting light objects above shoulder height.',
 'Schouder-druk-boven-hoofd oefening voor het bewaren van schouderhoogtekracht voor dagelijkse activiteiten.',
 '',
 3, 10, 0, 45, 'medium', 'functional',
 'Use light dumbbells or filled water bottles (0.5–1 kg). Do not lock elbows at top. Stop if neck pain occurs.',
 'Lichte dumbells of gevulde waterflessen (0,5-1 kg). Geen gestrekte ellebogen bovenaan. Stop bij nekpijn.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright in a chair with a light weight in each hand at shoulder height, elbows at 90 degrees.', 'Zit rechtop in een stoel met een licht gewicht in elke hand op schouderhoogte, ellebogen 90 graden.' FROM exercises WHERE title='Seated Shoulder Press';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Press both arms upward until nearly straight, then slowly lower back to shoulder height.', 'Duw beide armen omhoog tot bijna gestrekt, laat dan langzaam zakken tot schouderhoogte.' FROM exercises WHERE title='Seated Shoulder Press';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Keep the core engaged and avoid arching the lower back.', 'Houd de kern gespannen en vermijd het omhoogkomen van de lage rug.' FROM exercises WHERE title='Seated Shoulder Press';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Shoulder Press' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Shoulder Press' AND p.name='Osteoporosis';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Trunk Side Bend',
 'Zittende Zijwaartse Romp Buiging',
 'Stretches the lateral trunk muscles and quadratus lumborum while seated. Improves lateral reach and trunk flexibility for dressing and reaching.',
 'Rekt de zijwaartse rompspieren en quadratus lumborum. Verbetert zijwaarts reiken voor aankleden.',
 '',
 2, 8, 0, 20, 'easy', 'acute',
 'Move slowly, breathe out as you bend. Do not twist — pure side bend only.',
 'Langzaam bewegen, uitademen bij buiging. Niet draaien — puur zijwaarts buigen.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright with hands resting on your thighs.', 'Zit rechtop met handen op uw dijen.' FROM exercises WHERE title='Seated Trunk Side Bend';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Slide the right hand down the right thigh, letting the trunk bend sideways to the right.', 'Schuif de rechterhand omlaag over het rechter dijbeen, laat de romp zijwaarts buigen.' FROM exercises WHERE title='Seated Trunk Side Bend';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 5 seconds, return to upright, then bend to the left. That is 1 rep.', 'Houd 5 seconden, keer terug naar rechtop, buig dan naar links. Dat is 1 herhaling.' FROM exercises WHERE title='Seated Trunk Side Bend';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Trunk Side Bend' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Trunk Side Bend' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Hip Flexion (Knee Lift)',
 'Zittende Heupflexie (Knieheffing)',
 'Strengthens hip flexors and quadriceps while seated for safe walking initiation, stair climbing, and getting out of bed.',
 'Versterkt heupflexoren en quadriceps in zittende positie voor veilig lopen, traplopen en opstaan uit bed.',
 '',
 3, 12, 0, 30, 'easy', 'subacute',
 'Progress by adding an ankle weight. Keep the back upright — do not lean back.',
 'Progressie met enkelgewicht. Rug rechtop houden — niet naar achteren leunen.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright at the front of a chair with feet flat on the floor.', 'Zit rechtop aan de voorkant van een stoel met voeten plat op de vloer.' FROM exercises WHERE title='Seated Hip Flexion (Knee Lift)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Lift the right knee upward, bringing the foot off the floor about 15–20 cm.', 'Hef de rechter knie omhoog, voet van de vloer circa 15-20 cm.' FROM exercises WHERE title='Seated Hip Flexion (Knee Lift)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, lower slowly. Complete all reps before switching sides.', 'Houd 2 seconden, langzaam zakken. Alle herhalingen voor de wissel.' FROM exercises WHERE title='Seated Hip Flexion (Knee Lift)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hip Flexion (Knee Lift)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hip Flexion (Knee Lift)' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Hip Flexion (Knee Lift)' AND p.name='Falls Prevention';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Chin Tuck (Cervical Retraction)',
 'Kin Intrekking (Cervicale Retractie)',
 'Corrects forward head posture common in elderly patients, strengthens deep cervical flexors, and reduces neck and shoulder pain from poor sitting posture.',
 'Corrigeert voorwaartse hoofdhouding, versterkt diepe cervicale flexoren en vermindert nek- en schouderpijn.',
 '',
 3, 10, 0, 15, 'easy', 'acute',
 'Think "make a double chin". Only the head moves, not the whole neck. Do not tilt the head — pure retraction.',
 'Denk aan "maak een dubbele kin". Alleen het hoofd beweegt. Geen kanteling — puur intrekking.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright with eyes looking straight ahead.', 'Zit rechtop met ogen recht vooruit.' FROM exercises WHERE title='Chin Tuck (Cervical Retraction)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Gently draw your chin backward (not downward) as if making a double chin.', 'Trek voorzichtig uw kin naar achteren (niet naar beneden) alsof u een dubbele kin maakt.' FROM exercises WHERE title='Chin Tuck (Cervical Retraction)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 5 seconds, then relax. You should feel a gentle stretch at the base of the skull.', 'Houd 5 seconden vast, ontspan dan. U voelt een zachte rek aan de basis van de schedel.' FROM exercises WHERE title='Chin Tuck (Cervical Retraction)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Chin Tuck (Cervical Retraction)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Chin Tuck (Cervical Retraction)' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Lateral Leg Raise (Side-Lying)',
 'Zijwaarts Beenheffing (Zijligging)',
 'Strengthens the hip abductors from a safe side-lying position. Foundational for hip stability, fall prevention, and post-hip-fracture rehabilitation.',
 'Versterkt de heupabductoren vanuit veilige zijligging. Fundamenteel voor heupstabiliteit en valpreventie.',
 '',
 3, 12, 0, 30, 'easy', 'subacute',
 'Keep the leg in neutral — not rotated inward or outward. Do not hike the hip. Progress with ankle weight.',
 'Been in neutrale positie. Geen inwaartse of uitwaartse rotatie. Heupen niet optrekken. Progressie met enkelgewicht.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Lie on your side with the body in a straight line from head to heel.', 'Lig op uw zij met het lichaam in een rechte lijn van hoofd tot hiel.' FROM exercises WHERE title='Lateral Leg Raise (Side-Lying)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Keeping the top leg straight, slowly raise it upward about 30–40 cm.', 'Houd het bovenste been gestrekt en hef het langzaam op circa 30-40 cm.' FROM exercises WHERE title='Lateral Leg Raise (Side-Lying)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then lower slowly. Complete all reps before rolling to the other side.', 'Houd 2 seconden vast, laat langzaam zakken. Alle herhalingen voor draaien.' FROM exercises WHERE title='Lateral Leg Raise (Side-Lying)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Leg Raise (Side-Lying)' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Leg Raise (Side-Lying)' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Lateral Leg Raise (Side-Lying)' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Quad Set (Isometric)',
 'Quadriceps Aanspanning (Isometrisch)',
 'Isometric quadriceps contraction performed lying or sitting, safe in all post-operative stages. Maintains quad activation when weight-bearing is restricted.',
 'Isometrische quadriceps-aanspanning, veilig in alle postoperatieve stadia. Behoudt quadriceps-activatie bij belastingsbeperking.',
 '',
 3, 10, 0, 15, 'easy', 'acute',
 'Push the back of the knee into the bed/mat. Hold 5 seconds. Also called "quad set". Good first exercise post-surgery.',
 'Druk achterkant knie in bed/mat. Houd 5 seconden. Goed als eerste oefening na operatie.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Lie on your back or sit with the leg extended flat.', 'Lig op uw rug of zit met het been gestrekt plat.' FROM exercises WHERE title='Quad Set (Isometric)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Tighten the quadriceps by pushing the back of the knee down toward the mat, as if trying to flatten it.', 'Span de quadriceps aan door de achterkant van de knie naar beneden te duwen richting de mat.' FROM exercises WHERE title='Quad Set (Isometric)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 5 seconds, then fully relax for 3 seconds. Breathe normally.', 'Houd 5 seconden vast, ontspan dan volledig 3 seconden. Normaal ademen.' FROM exercises WHERE title='Quad Set (Isometric)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Set (Isometric)' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Set (Isometric)' AND p.name='Hip Fracture';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Quad Set (Isometric)' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Terminal Knee Extension (TKE)',
 'Terminale Knie-extensie (TKE)',
 'Activates the VMO portion of the quadriceps in the last 30 degrees of knee extension. Critical for knee stability and stair negotiation in older adults.',
 'Activeert het VMO-gedeelte van de quadriceps in de laatste 30 graden knieextensie. Cruciaal voor kniestabiliteit bij ouderen.',
 '',
 3, 15, 0, 30, 'medium', 'functional',
 'Use a resistance band looped behind the knee at a doorframe. Maintain upright posture. Do not hyperextend.',
 'Gebruik weerstandsband achter knie bij deurpost. Rechtopstaande houding. Geen hyperextensie.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand facing a doorframe with a resistance band looped around the doorframe at knee height and behind your right knee.', 'Sta voor een deurpost met een weerstandsband om de deurpost op kniehoogte en achter uw rechter knie.' FROM exercises WHERE title='Terminal Knee Extension (TKE)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Start with the knee slightly bent, then straighten it fully against the band resistance.', 'Begin met de knie licht gebogen, strek hem dan volledig uit tegen de bandweerstand.' FROM exercises WHERE title='Terminal Knee Extension (TKE)';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds at full extension, then slowly allow the knee to bend back. Repeat all reps on one leg.', 'Houd 2 seconden bij volledige extensie, laat de knie langzaam terugbuigen. Alle herhalingen op één been.' FROM exercises WHERE title='Terminal Knee Extension (TKE)';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Terminal Knee Extension (TKE)' AND p.name='Knee Osteoarthritis';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Terminal Knee Extension (TKE)' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Terminal Knee Extension (TKE)' AND p.name='Falls Prevention';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Finger Flexion and Extension',
 'Vinger Flexie en Extensie',
 'Maintains finger and hand joint mobility required for grip, writing, dressing buttons, and fine motor activities in daily life.',
 'Behoudt vinger- en handgewrichtsmobiliteit voor grijpen, schrijven, knopen en fijne motoriek.',
 '',
 2, 10, 0, 10, 'easy', 'acute',
 'Perform slowly and gently. Warm hands in warm water beforehand if stiff. Make a complete fist then full spread.',
 'Langzaam en zacht uitvoeren. Verwarm handen in warm water bij stijfheid. Volledige vuist dan volledige spreiding.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Hold both hands out in front of you with fingers straight.', 'Houd beide handen voor u met gestrekte vingers.' FROM exercises WHERE title='Finger Flexion and Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Slowly curl all fingers into a loose fist over 3 seconds.', 'Krul alle vingers langzaam in een losse vuist over 3 seconden.' FROM exercises WHERE title='Finger Flexion and Extension';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold 2 seconds, then slowly spread all fingers as wide as possible.', 'Houd 2 seconden vast, spreid dan alle vingers zo wijd mogelijk.' FROM exercises WHERE title='Finger Flexion and Extension';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Finger Flexion and Extension' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Finger Flexion and Extension' AND p.name='Parkinson''s Disease';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Backward Walking',
 'Achterwaarts Lopen',
 'Challenges balance, proprioception, and spatial awareness in a novel plane. Activates different gait muscles and highly effective for fall prevention.',
 'Daagt balans, proprioceptie en ruimtelijk bewustzijn uit in een nieuw vlak. Activeert andere loopspieren.',
 '',
 3, 10, 0, 60, 'medium', 'functional',
 'Perform in a clear corridor alongside a wall. 10 steps = 1 rep. Progress to no hand contact. Stop if dizziness occurs.',
 'In een vrije gang langs een muur. 10 stappen = 1 herhaling. Bouw af naar geen handcontact. Stop bij duizeligheid.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Stand in a clear corridor with one hand lightly touching the wall beside you.', 'Sta in een vrije gang met één hand licht aanrakend de muur naast u.' FROM exercises WHERE title='Backward Walking';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Look over one shoulder to check the path is clear, then take slow backward steps.', 'Kijk over één schouder om de weg vrij te zien, neem dan langzame achterwaartse stappen.' FROM exercises WHERE title='Backward Walking';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Place the toe down first (opposite to normal walking), then the heel. Take 10 steps back.', 'Voorzijde van de voet eerst neer (omgekeerd aan normaal lopen), dan de hiel. 10 stappen terug.' FROM exercises WHERE title='Backward Walking';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Backward Walking' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Backward Walking' AND p.name='Parkinson''s Disease';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Backward Walking' AND p.name='General Deconditioning';

-- ────────────────────────────────────────────────────────────────────────────

INSERT OR IGNORE INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl) VALUES
('Seated Calf Raises',
 'Zittende Kuitheffen',
 'A low-intensity calf and ankle exercise for patients who cannot stand. Reduces ankle oedema and maintains calf muscle pump function in bed-bound or seated patients.',
 'Lage-intensiteit kuit- en enkeloefening voor patiënten die niet kunnen staan. Vermindert enkeloedeem.',
 '',
 3, 20, 0, 20, 'easy', 'acute',
 'Both feet simultaneously. Rise as high as possible. Can be combined with ankle circles.',
 'Beide voeten tegelijk. Zo hoog mogelijk heffen. Kan worden gecombineerd met enkelbewegingen.');

INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 1, 'Sit upright in a chair with feet flat on the floor, hip-width apart.', 'Zit rechtop in een stoel met voeten plat op de vloer, heupbreedte.' FROM exercises WHERE title='Seated Calf Raises';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 2, 'Raise both heels off the floor as high as possible, rising onto the balls of your feet.', 'Hef beide hielen zo hoog mogelijk van de vloer, kom op de ballen van uw voeten.' FROM exercises WHERE title='Seated Calf Raises';
INSERT OR IGNORE INTO instructions (exercise_id, step_number, text, text_nl) SELECT id, 3, 'Hold briefly at the top, then lower both heels back to the floor.', 'Houd kort vast bovenaan, laat beide hielen terug naar de vloer.' FROM exercises WHERE title='Seated Calf Raises';

INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Calf Raises' AND p.name='General Deconditioning';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Calf Raises' AND p.name='Falls Prevention';
INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) SELECT e.id, p.id FROM exercises e, pathologies p WHERE e.title='Seated Calf Raises' AND p.name='Hip Fracture';
`

// seedImages sets image_url for exercises that were seeded without one.
// Uses WHERE image_url='' so user-edited images are never overwritten.
const seedImages = `
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/a/a3/Quad_setting_exercise.png' WHERE title='Quad Sets' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/7/70/Straight-leg-test.gif' WHERE title='Straight Leg Raise' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/6/6d/Leg_extensions_1.svg' WHERE title='Terminal Knee Extension' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/8/82/Squats.svg' WHERE title='Single Leg Squat' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/8/80/Lying_rear_lateral_raise_1.svg' WHERE title='Side-lying External Rotation' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/d6/Back_flys_exercise_band_1.svg' WHERE title='Scapular Wall Slide' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/5/5e/Bent_knee_hip_raise_1.svg' WHERE title='Knee to Chest Stretch' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/0a/Birddog_exercise.svg' WHERE title='Bird Dog' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e1/Standing-calf-raises-1.svg' WHERE title='Eccentric Heel Drop' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e3/Balance_with_one_leg.JPG' WHERE title='Single Leg Balance' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/a/a9/Squat-CDC_strength_training_for_older_adults.gif' WHERE title='Sit-to-Stand' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/1/10/Toe_stand-CDC_strength_training_for_older_adults.gif' WHERE title='Heel Raises (Standing)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/05/Knee_extension-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Marching' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/7/7a/Wallpushup-CDC_strength_training_for_older_adults.gif' WHERE title='Wall Push-Ups' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/db/Hip_abduction-CDC_strength_training_for_older_adults.gif' WHERE title='Standing Hip Abduction' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/03/Ankle_circles_1.svg' WHERE title='Ankle Pumps' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/05/Knee_extension-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Knee Extension' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e3/Balance_with_one_leg.JPG' WHERE title='Tandem Stance' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/a/a9/Squat-CDC_strength_training_for_older_adults.gif' WHERE title='Mini Squat (with Support)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/4/41/Chest_stretch-CDC_strength_training_for_older_adults.gif' WHERE title='Shoulder Rolls' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/c/ca/Step_up-CDC_strength_training_for_older_adults.gif' WHERE title='Step-Ups (Low Step)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/ec/Grip_strength-CDC_strength_training_for_older_adults.gif' WHERE title='Grip Strengthening' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/db/Hip_abduction-CDC_strength_training_for_older_adults.gif' WHERE title='Lateral Weight Shifts' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/db/Hip_abduction-CDC_strength_training_for_older_adults.gif' WHERE title='Side Stepping' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/b/ba/Bridge_exercise.svg' WHERE title='Supine Hip Bridge' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/8/80/Lying_rear_lateral_raise_1.svg' WHERE title='Side-Lying Clamshell' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/d8/One_legged_cable_kickback_1.svg' WHERE title='Standing Hip Extension' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/9/9c/Knee_curl-CDC_strength_training_for_older_adults.gif' WHERE title='Standing Hamstring Curl' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e1/Standing-calf-raises-1.svg' WHERE title='Single Leg Calf Raise' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/6/66/Biceps_curl-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Bicep Curls' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/b/b1/Seated_rear_lateral_cable_raise_1.svg' WHERE title='Shoulder External Rotation (Band)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/3/32/Hamstring_stretch-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Hamstring Stretch' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/a/af/Lunge-CDC_strength_training_for_older_adults.gif' WHERE title='Standing Hip Flexor Stretch' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/8/8d/Backstretch-CDC_strength_training_for_older_adults.gif' WHERE title='Thoracic Extension over Chair' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e1/Standing-calf-raises-1.svg' WHERE title='Calf Stretch at Wall' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/05/Pelvic_tilt-CDC_strength_training_for_older_adults.gif' WHERE title='Pelvic Floor Exercises' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/5/5e/Bent_knee_hip_raise_1.svg' WHERE title='Supine Knee-to-Chest Stretch' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/c/ca/Step_up-CDC_strength_training_for_older_adults.gif' WHERE title='Marching in Place' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/b/b2/Overhead_press-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Shoulder Press' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/3/39/Side_bend_with_dumbbell_1.svg' WHERE title='Seated Trunk Side Bend' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/6/6d/Leg_extensions_1.svg' WHERE title='Seated Hip Flexion (Knee Lift)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/1/1b/Body_leg_lifts_1.svg' WHERE title='Lateral Leg Raise (Side-Lying)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/a/a3/Quad_setting_exercise.png' WHERE title='Quad Set (Isometric)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/6/6d/Leg_extensions_1.svg' WHERE title='Terminal Knee Extension (TKE)' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/7/7d/Finger_marching-CDC_strength_training_for_older_adults.gif' WHERE title='Finger Flexion and Extension' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/6/67/Crunch_exercise.svg' WHERE title='Dead Bug' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/d/d3/Abdominal_curl-CDC_strength_training_for_older_adults.gif' WHERE title='Seated Trunk Rotation' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/e/e3/Balance_with_one_leg.JPG' WHERE title='Heel-Toe Walking' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/7/7a/Wallpushup-CDC_strength_training_for_older_adults.gif' WHERE title='Wall Angels' AND image_url='';
UPDATE exercises SET image_url='https://upload.wikimedia.org/wikipedia/commons/0/03/Ankle_circles_1.svg' WHERE title='Wrist Circles and Flexion' AND image_url='';
`

// seedTranslations adds Dutch translations for the original 14 exercises (IDs 1–2, 4–14).
// Each statement is guarded with AND title_nl='' so it is safe to run repeatedly.
const seedTranslations = `
-- ── Quad Sets ─────────────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Quadriceps Aanspanning',
    description_nl='Een isometrische quadricepscontractie uitgevoerd in rugligging om zwelling te verminderen, atrofie te voorkomen en vrijwillige quadricepscontrole te herstellen in de vroege postoperatieve fase.',
    notes_nl='Houd elke contractie 5–6 seconden vast. Zorg ervoor dat de knie volledig gestrekt is. Kan worden uitgevoerd met een opgerold handdoek onder de knie voor comfort.'
WHERE title='Quad Sets' AND title_nl='';

UPDATE instructions SET text_nl='Ga op uw rug liggen met uw geopereerde been gestrekt op het bed of de vloer.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Quad Sets') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Leg indien nodig een klein opgerold handdoekje onder uw knie voor comfort.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Quad Sets') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Span uw dijspier aan door de achterkant van uw knie stevig naar beneden te drukken.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Quad Sets') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd de contractie 5–6 seconden vast en ontspan dan langzaam.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Quad Sets') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Rust 2 seconden tussen elke herhaling.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Quad Sets') AND step_number=5 AND text_nl='';

-- ── Straight Leg Raise ────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Gestrekte Beenheffen',
    description_nl='Een oefening zonder gesloten kinetische keten die de quadriceps en heupbuigers versterkt zonder stress te leggen op het herstellende ACL-transplantaat of de operatieplaats.',
    notes_nl='Houd de quad gedurende de hele beweging samengetrokken om het transplantaat te beschermen. Vermijd bij aanwezigheid van aanzienlijke quad-achterstand.'
WHERE title='Straight Leg Raise' AND title_nl='';

UPDATE instructions SET text_nl='Ga op uw rug liggen, buig het niet-aangedane been en zet die voet plat op de vloer.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Straight Leg Raise') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Span de quad aan op uw gestrekte (aangedane) been.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Straight Leg Raise') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Til het gestrekte been op tot de hoogte van de andere knie, met de voet geflecteerd.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Straight Leg Raise') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd 2 seconden vast bovenaan en laat dan langzaam zakken.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Straight Leg Raise') AND step_number=4 AND text_nl='';

-- ── Terminal Knee Extension ───────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Terminale Knie-extensie',
    description_nl='Een weerstandsbandoefening die terminale (laatste 30°) knie-extensie isoleert om de VMO selectief te activeren en volledige extensie onder belasting te herstellen.',
    notes_nl='Verankeer de band op kniehoogte achter de patiënt. Veelvoorkomende fout: de knie in hyperextensie laten gaan.'
WHERE title='Terminal Knee Extension' AND title_nl='';

UPDATE instructions SET text_nl='Verankeer een weerstandsband op kniehoogte en leg deze achter uw knie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Terminal Knee Extension') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Sta met het gezicht naar het ankerpunt, voeten schouderbreedte uit elkaar.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Terminal Knee Extension') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Buig de aangedane knie licht tot ~30°, houd de heupen gelijk.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Terminal Knee Extension') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Strek de knie volledig tegen de bandweerstand, span de quad aan aan het einde van de beweging.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Terminal Knee Extension') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Keer langzaam terug naar de beginstand van 30° buiging. Niet hyperextensie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Terminal Knee Extension') AND step_number=5 AND text_nl='';

-- ── Single Leg Squat ──────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Eenbeens Kniebuiging',
    description_nl='Een functionele eenbeens kniebuiging die quadricepskracht, heupstabiliteit en neuromusculaire controle uitdaagt. Een sleuteloefening voor terugkeer naar sportgereedheid.',
    notes_nl='Let op valgus-instorting van de knie. De patiënt moet dit pijnvrij kunnen uitvoeren vóór toestemming voor terugkeer naar sport.'
WHERE title='Single Leg Squat' AND title_nl='';

UPDATE instructions SET text_nl='Sta op het aangedane been met de armen naar voren gestrekt voor balans.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Squat') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Zak langzaam in een eenbeens kniebuiging tot ongeveer 60° knieflexie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Squat') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Houd uw knie gericht over uw tweede teen — laat hem niet naar binnen zakken.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Squat') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd een rechtopstaande romp en gelijke heupen gedurende de hele beweging.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Squat') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Duw door de hiel om terug te staan.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Squat') AND step_number=5 AND text_nl='';

-- ── Pendulum Circles ──────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Pendelbewegingen',
    description_nl='Een passieve, zwaartekracht-geholpen schoudermobiliteitsoefening die rompmomentum gebruikt om zachte glenohumerale distractie te produceren en pijn en spierbewaking te verminderen.',
    notes_nl='Patiënt leunt over een tafel en laat de arm vrij hangen. Beweging komt van de romp, niet de schouder. Gebruik zowel rechtsom als linksom cirkels.'
WHERE title='Pendulum Circles' AND title_nl='';

UPDATE instructions SET text_nl='Leun naar voren en ondersteun uzelf met uw niet-aangedane arm op een tafel of stoel.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Pendulum Circles') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Laat uw aangedane arm vrij naar de vloer hangen — volledig ontspannen.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Pendulum Circles') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Gebruik een zacht lichaamswieging om kleine rechtsom cirkelbeweging te creëren met het hangende arm.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Pendulum Circles') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Na 10 cirkels, verander richting voor 10 linksom cirkels.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Pendulum Circles') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Houd de schouders volledig ontspannen — de beweging is passief.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Pendulum Circles') AND step_number=5 AND text_nl='';

-- ── Side-lying External Rotation ─────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Zijligging Buitenwaartse Rotatie',
    description_nl='Een geïsoleerde rotatormanchetversterkingsoefening gericht op de infraspinatus en teres minor in een zwaartekrachtgeminimaliseerde positie.',
    notes_nl='Houd de elleboog op 90° en dicht tegen de zij gedurende de hele oefening. Stop bij neutraal (0°) rotatie — vermijd overmatige buitenwaartse rotatie in de acute/subacute fase.'
WHERE title='Side-lying External Rotation' AND title_nl='';

UPDATE instructions SET text_nl='Ga op uw niet-aangedane zij liggen met uw aangedane arm bovenop, elleboog gebogen tot 90°.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Side-lying External Rotation') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Leg een kleine handdoekrol onder uw elleboog om hem licht van uw zij te houden.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Side-lying External Rotation') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Met een licht haltertje, rotateer de arm langzaam omhoog zo ver als comfortabel.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Side-lying External Rotation') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd 2 seconden bovenaan vast en laat dan langzaam terug naar de startpositie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Side-lying External Rotation') AND step_number=4 AND text_nl='';

-- ── Scapular Wall Slide ───────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Scapulair Wandschuifbeweging',
    description_nl='Een gesloten kinetische keten scapulaire stabilisatieoefening die opwaartse rotatie en serratus anterior activatie traint om de subacromiale ruimte tijdens elevatie te verbeteren.',
    notes_nl='Patiënt moet licht contact met de wand houden gedurende de oefening. Vermijd ophalen van schouders — aanwijzing: "houd schouders weg van oren".'
WHERE title='Scapular Wall Slide' AND title_nl='';

UPDATE instructions SET text_nl='Sta met uw rug tegen een gladde wand, voeten 15 cm van de basis.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Scapular Wall Slide') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Plaats beide armen tegen de wand in een "doelpaal" positie (90° schouder, 90° elleboog).'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Scapular Wall Slide') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Schuif uw armen met de achterkant tegen de wand langzaam omhoog boven het hoofd.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Scapular Wall Slide') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Knijp uw schouderbladen naar beneden en samen terwijl u uw armen opheft.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Scapular Wall Slide') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Schuif langzaam terug naar de begindoelpaal positie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Scapular Wall Slide') AND step_number=5 AND text_nl='';

-- ── Knee to Chest Stretch ─────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Knie naar Borst Rek',
    description_nl='Een zachte lumbale flexie-mobilisatie die zenuwwortelspanning vermindert, de lumbale extensoren rekt en symptomatische verlichting biedt in de acute fase van lage rugpijn.',
    notes_nl='Houd elke rek 20–30 seconden. Voer beiderzijds uit. Vermijd als deze positie beensymptomen reproduceert of verergert (mogelijke discbetrokkenheid).'
WHERE title='Knee to Chest Stretch' AND title_nl='';

UPDATE instructions SET text_nl='Ga op uw rug liggen met gebogen knieën en voeten plat op de vloer.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Knee to Chest Stretch') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Breng één knie omhoog naar uw borst en pak achter de dij of het scheenbeen vast.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Knee to Chest Stretch') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Trek de knie voorzichtig naar uw borst totdat u een comfortabele rek in uw onderrug voelt.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Knee to Chest Stretch') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd 20–30 seconden vast, normaal ademend. Wissel dan van been.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Knee to Chest Stretch') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Breng tot slot beide knieën tegelijk naar de borst voor een laatste rek.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Knee to Chest Stretch') AND step_number=5 AND text_nl='';

-- ── Bird Dog ──────────────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Bird Dog',
    description_nl='Een core stabilisatieoefening die anti-rotatie en lumbale multifidus activatie traint door contralaterale ledemaat extensie in een viervoets positie.',
    notes_nl='De wervelkolom moet neutraal blijven (niet doorzakken of krommen). Kwaliteit van beweging boven kwantiteit. Aanwijzing: "denk aan het balanceren van een glas water op uw onderrug".'
WHERE title='Bird Dog' AND title_nl='';

UPDATE instructions SET text_nl='Begin op handen en knieën met polsen onder schouders en knieën onder heupen.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Bird Dog') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Span uw core voorzichtig aan — trek uw navel licht in.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Bird Dog') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Strek tegelijkertijd uw rechterarm naar voren en uw linkerbeen naar achteren.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Bird Dog') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd 2–3 seconden vast, rug plat en heupen gelijk.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Bird Dog') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Keer langzaam terug naar de startpositie en herhaal aan de andere kant.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Bird Dog') AND step_number=5 AND text_nl='';

-- ── Dead Bug ──────────────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Dead Bug',
    description_nl='Een rugliggende core stabilisatieoefening die lumbale wervelkolomstabiliteit uitdaagt door gecontroleerde contralaterale ledemaat extensie met behoud van een neutraal bekken.',
    notes_nl='De onderrug moet tijdens de hele oefening plat op de vloer blijven — geen lumbale extensie toegestaan. Begin met alleen arm- of beenvarianten als de volledige beweging te uitdagend is.'
WHERE title='Dead Bug' AND title_nl='';

UPDATE instructions SET text_nl='Ga op uw rug liggen met armen wijzend naar het plafond en knieën gebogen op 90° in de lucht (tafelbladpositie).'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Dead Bug') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Druk uw onderrug stevig op de vloer en houd dit contact gedurende de hele oefening.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Dead Bug') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Strek langzaam uw rechterarm boven uw hoofd en uw linkerbeen recht, net boven de vloer zwevend.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Dead Bug') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd 2 seconden vast en keer terug naar de startpositie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Dead Bug') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Herhaal aan de andere kant. Als uw onderrug omhoog komt, verminder dan uw bewegingsbereik.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Dead Bug') AND step_number=5 AND text_nl='';

-- ── Plantar Fascia Stretch ────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Plantaire Fascia Rek',
    description_nl='Een zelfrekoefening van de plantaire fascia en intrinsieke voetspieren, het meest effectief als uitgevoerd bij het opstaan vóór de eerste stappen van de dag.',
    notes_nl='Het meest gunstig als eerste ding ''s ochtends vóór gewichtsdragen. Houd elke rek 20–30 seconden.'
WHERE title='Plantar Fascia Stretch' AND title_nl='';

UPDATE instructions SET text_nl='Zit op de rand van een stoel of in bed voor het opstaan.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Plantar Fascia Stretch') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Kruis uw aangedane voet over de andere knie.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Plantar Fascia Stretch') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Pak de tenen van de aangedane voet en trek ze voorzichtig terug naar uw scheen.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Plantar Fascia Stretch') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='U moet een rek voelen langs de boog en de onderkant van uw voet.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Plantar Fascia Stretch') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Houd 30 seconden vast, ontspan en herhaal.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Plantar Fascia Stretch') AND step_number=5 AND text_nl='';

-- ── Eccentric Heel Drop ───────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Excentrische Hielverlaging',
    description_nl='De gouden standaard tendonbelastingsoefening voor Achillespees tendinopathie. Excentrische belasting bevordert peescollageen remodellering en verhoogt mechanische tolerantie.',
    notes_nl='Gebruik beide benen om omhoog te komen, daarna langzaam laten zakken op het aangedane been alleen. Enig ongemak tijdens de oefening is normaal (maximaal 5/10) — pijn mag niet langer dan 24 uur aanhouden na de oefening.'
WHERE title='Eccentric Heel Drop' AND title_nl='';

UPDATE instructions SET text_nl='Sta op de rand van een trede met de ballen van beide voeten op de trede, hielen hangend.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Eccentric Heel Drop') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Kom op beide voeten omhoog naar de bovenste positie (kuit omhoog).'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Eccentric Heel Drop') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Verschuif uw gewicht naar het aangedane been alleen.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Eccentric Heel Drop') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Laat uw hiel langzaam zakken onder het niveau van de trede over 3–4 seconden.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Eccentric Heel Drop') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='Gebruik beide voeten om omhoog te komen en herhaal.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Eccentric Heel Drop') AND step_number=5 AND text_nl='';

-- ── Single Leg Balance ────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Eenbeens Balans',
    description_nl='Een fundamentele proprioceptieoefening die enkelmechanoreceptoren hertraint en neuromusculaire stabiliteit herstelt na laterale enkelverzwikking.',
    notes_nl='Progressie door oppervlakken: stevige vloer → schuimmat → BOSU. Voeg perturbatieuitdagingen toe (bal vangen) zodra 30 seconden op stabiel oppervlak bereikt is.'
WHERE title='Single Leg Balance' AND title_nl='';

UPDATE instructions SET text_nl='Sta nabij een wand of stoel voor veiligheid bij balansverlies.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Balance') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Verschuif uw gewicht naar de aangedane enkel en til de andere voet licht op van de vloer.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Balance') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Balanceer 30 seconden, uw enkel stabiel houdend en blik gericht op een punt voor u.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Balance') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Als 30 seconden gemakkelijk is, ga dan over op een schuimmat of voeg een kleine perturbatieuitdaging toe.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Single Leg Balance') AND step_number=4 AND text_nl='';

-- ── Chin Tucks ────────────────────────────────────────────────────────────────
UPDATE exercises SET
    title_nl='Kinintrekking',
    description_nl='Een cervicale retractieoefening die de diepe cervicale flexoren versterkt en een voorovergebogen hoofdhouding corrigeert, de belangrijkste oorzaak van cervicogene hoofdpijn en bovenste nekpijn.',
    notes_nl='Beweging is een pure retractie (naar achteren schuiven), NIET een flexie (kin omlaag). Aanwijzing: "maak een dubbele kin". Kan zittend of rugliggend worden uitgevoerd.'
WHERE title='Chin Tucks' AND title_nl='';

UPDATE instructions SET text_nl='Zit rechtop of ga op uw rug liggen. Ontspan uw kaak en schouders.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Chin Tucks') AND step_number=1 AND text_nl='';
UPDATE instructions SET text_nl='Houd uw ogen gelijk, trek uw kin voorzichtig recht naar achteren — alsof u een dubbele kin maakt.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Chin Tucks') AND step_number=2 AND text_nl='';
UPDATE instructions SET text_nl='Kantel uw hoofd niet omlaag — de beweging is een horizontale verschuiving naar achteren.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Chin Tucks') AND step_number=3 AND text_nl='';
UPDATE instructions SET text_nl='Houd de ingetrokken positie 5 seconden vast en keer dan langzaam terug.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Chin Tucks') AND step_number=4 AND text_nl='';
UPDATE instructions SET text_nl='U moet een zachte rek aan de basis van de schedel voelen. Stop als symptomen uitstralen.'
WHERE exercise_id=(SELECT id FROM exercises WHERE title='Chin Tucks') AND step_number=5 AND text_nl='';
`
