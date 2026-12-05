#import "PTAppIconView.h"
#import "PTIconLoader.h"
#import "PTTheme.h"

@implementation PTAppIconView {
    UIImageView *_image;
    UILabel *_initial;
    NSURL *_icon;
}

- (instancetype)initWithSize:(CGFloat)size {
    if ((self = [super initWithFrame:CGRectMake(0, 0, size, size)])) {
        self.translatesAutoresizingMaskIntoConstraints = NO;
        [NSLayoutConstraint activateConstraints:@[[self.widthAnchor constraintEqualToConstant:size],
                                                  [self.heightAnchor constraintEqualToConstant:size]]];
        self.layer.cornerRadius = size * 0.2237;   // the home screen's proportion
        self.layer.cornerCurve = kCACornerCurveContinuous;
        self.layer.masksToBounds = YES;
        self.layer.borderWidth = 1 / UIScreen.mainScreen.scale;
        self.backgroundColor = PTTheme.accent;
        _initial = [UILabel new];
        _initial.font = [UIFont systemFontOfSize:size * 0.46 weight:UIFontWeightSemibold];
        _initial.textColor = UIColor.whiteColor;
        _initial.textAlignment = NSTextAlignmentCenter;
        _initial.frame = self.bounds;
        _initial.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
        [self addSubview:_initial];
        _image = [[UIImageView alloc] initWithFrame:self.bounds];
        _image.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
        _image.contentMode = UIViewContentModeScaleAspectFill;
        [self addSubview:_image];
        self.isAccessibilityElement = NO;
        [self updateBorder];
    }
    return self;
}

- (void)updateBorder {
    self.layer.borderColor = [UIColor.separatorColor resolvedColorWithTraitCollection:self.traitCollection].CGColor;
}

- (void)traitCollectionDidChange:(UITraitCollection *)previous {
    [super traitCollectionDidChange:previous];
    [self updateBorder];
}

- (void)showName:(NSString *)name icon:(NSURL *)icon {
    _initial.text = name.length ? [[name substringToIndex:[name rangeOfComposedCharacterSequenceAtIndex:0].length] uppercaseString] : @"";
    if ([icon isEqual:_icon] && _image.image) return;
    _icon = icon;
    _image.image = nil;
    if (!icon) return;
    __weak PTAppIconView *me = self;
    UIImage *img = [PTIconLoader.shared iconFor:icon done:^(UIImage *loaded) {
        PTAppIconView *v = me;
        if (!v || ![v->_icon isEqual:icon]) return;   // reused for another app meanwhile
        v->_image.alpha = 0;
        v->_image.image = loaded;
        [UIView animateWithDuration:0.2 animations:^{ v->_image.alpha = 1; }];
    }];
    if (img) { _image.alpha = 1; _image.image = img; }
}

- (void)showImage:(UIImage *)image {
    _icon = nil;
    _image.alpha = 1;
    _image.image = image;
}

@end
